package provider

import (
	"context"
	"fmt"
	"os"
	"regexp"
	"strconv"
	"testing"

	"github.com/gmpinder/terraform-provider-pangolin/internal/client"
	"github.com/hashicorp/terraform-plugin-testing/compare"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
)

// hcHealthDomain matches the hc_health computed attribute's value domain:
// the server seeds "unhealthy" when the health check is enabled at create
// and "unknown" otherwise, and health probes may later move it to
// "healthy". Tests pin the domain, never the transient value.
var hcHealthDomain = regexp.MustCompile(`^(healthy|unhealthy|unknown)$`)

// TestAccAiProviderTarget_Basic covers the minimal signed-off example in
// examples/resources/pangolin_ai_provider_target/resource.tf: a custom
// provider in target routing mode (no upstream_url) carrying a target with
// only the required provider_id/site_id/ip/port attributes. Every optional
// attribute must land in its default or null state, and the import step
// pins the import identifier: a bare integer target id, like pangolin_target.
func TestAccAiProviderTarget_Basic(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("Acceptance tests skipped unless env 'TF_ACC' set")
	}

	// The provider and site fixture identities embed a random token so
	// parallel runs never share them.
	rName := testRandToken()

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		// Destroy testing: every target must be verifiably absent from the
		// API afterwards.
		CheckDestroy: testAccCheckGoneAfterDestroy("pangolin_ai_provider_target", testAccCheckAiProviderTargetGone),
		Steps: []resource.TestStep{
			{
				Config:            testAccAiProviderTargetConfigBasic(rName),
				ConfigStateChecks: testAccAiProviderTargetChecks(),
			},
			{
				// Import testing: the id is the bare numeric target id, so
				// the default import identifier from state suffices.
				// ImportStateVerify passes only when the follow-up Read
				// seeds every attribute, provider_id and site_id included,
				// from the target's own API row.
				ResourceName:      "pangolin_ai_provider_target.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

// testAccAiProviderTargetChecks asserts the minimal fixture: only the
// required attributes are configured, so every optional attribute must land
// in its default (method https, enabled true, priority 100) or null state,
// and the server-assigned computed attributes must be present.
func testAccAiProviderTargetChecks() []statecheck.StateCheck {
	return []statecheck.StateCheck{
		statecheck.CompareValuePairs("pangolin_ai_provider_target.test", tfjsonpath.New("provider_id"), "pangolin_ai_provider.test", tfjsonpath.New("id"), compare.ValuesSame()),
		statecheck.CompareValuePairs("pangolin_ai_provider_target.test", tfjsonpath.New("site_id"), "pangolin_site.test", tfjsonpath.New("id"), compare.ValuesSame()),
		statecheck.ExpectKnownValue("pangolin_ai_provider_target.test", tfjsonpath.New("ip"), knownvalue.StringExact("10.0.0.1")),
		statecheck.ExpectKnownValue("pangolin_ai_provider_target.test", tfjsonpath.New("port"), knownvalue.Int32Exact(8080)),
		// method is unset in the config: the server defaults the provider
		// target method to https.
		statecheck.ExpectKnownValue("pangolin_ai_provider_target.test", tfjsonpath.New("method"), knownvalue.StringExact("https")),
		statecheck.ExpectKnownValue("pangolin_ai_provider_target.test", tfjsonpath.New("enabled"), knownvalue.Bool(true)),
		// priority is unset in the config: the server defaults it to 100.
		statecheck.ExpectKnownValue("pangolin_ai_provider_target.test", tfjsonpath.New("priority"), knownvalue.Int32Exact(100)),
		// internal_port is allocated by the server at create.
		statecheck.ExpectKnownValue("pangolin_ai_provider_target.test", tfjsonpath.New("internal_port"), knownvalue.NotNull()),
		// No health check is configured, so the server seeds hcHealth
		// "unknown"; pin the domain, never the transient value.
		statecheck.ExpectKnownValue("pangolin_ai_provider_target.test", tfjsonpath.New("hc_health"), knownvalue.StringRegexp(hcHealthDomain)),
		statecheck.ExpectKnownValue("pangolin_ai_provider_target.test", tfjsonpath.New("id"), knownvalue.NotNull()),
		// Unset optionals land in state as null.
		statecheck.ExpectKnownValue("pangolin_ai_provider_target.test", tfjsonpath.New("path"), knownvalue.Null()),
		statecheck.ExpectKnownValue("pangolin_ai_provider_target.test", tfjsonpath.New("path_match_type"), knownvalue.Null()),
		statecheck.ExpectKnownValue("pangolin_ai_provider_target.test", tfjsonpath.New("rewrite_path"), knownvalue.Null()),
		statecheck.ExpectKnownValue("pangolin_ai_provider_target.test", tfjsonpath.New("rewrite_path_type"), knownvalue.Null()),
		statecheck.ExpectKnownValue("pangolin_ai_provider_target.test", tfjsonpath.New("health_check"), knownvalue.Null()),
	}
}

// TestAccAiProviderTarget_Full covers the full option surface of the
// signed-off example in
// examples/resources/pangolin_ai_provider_target/resource_full.tf: method,
// the path and rewrite pairs, a priority above the plain target's ceiling,
// and a health check with headers. It then flips every mutable attribute in
// place and finally proves the site_id replacement rule.
func TestAccAiProviderTarget_Full(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("Acceptance tests skipped unless env 'TF_ACC' set")
	}

	// The provider and site fixture identities embed a random token so
	// parallel runs never share them.
	rName := testRandToken()

	// targetID pins the target's id across the create and update steps so a
	// silent destroy+recreate cannot pass while the plan looks clean. It is
	// deliberately absent from the replacement step, where the id changes.
	targetID := statecheck.CompareValue(compare.ValuesSame())

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckGoneAfterDestroy("pangolin_ai_provider_target", testAccCheckAiProviderTargetGone),
		Steps: []resource.TestStep{
			{
				// Create and Read testing: the full option surface.
				Config: testAccAiProviderTargetConfigFull(rName),
				ConfigStateChecks: append(testAccAiProviderTargetFullChecks(rName),
					targetID.AddStateValue("pangolin_ai_provider_target.test", tfjsonpath.New("id")),
				),
			},
			{
				// Update and Read testing: every mutable attribute flips in
				// place. The plan must stay an update, not a replacement,
				// and the id must hold.
				Config: testAccAiProviderTargetConfigFullUpdated(rName),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("pangolin_ai_provider_target.test", plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: append(testAccAiProviderTargetFullUpdatedChecks(rName),
					targetID.AddStateValue("pangolin_ai_provider_target.test", tfjsonpath.New("id")),
				),
			},
			{
				// Changing site_id must plan a replacement, per the
				// signed-off schema contract. The PreApply check asserts the
				// replace; the step then applies it, and the state checks
				// confirm the recreated target sits on the new site.
				Config: testAccAiProviderTargetConfigFullMovedSite(rName),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("pangolin_ai_provider_target.test", plancheck.ResourceActionReplace),
					},
				},
				ConfigStateChecks: testAccAiProviderTargetFullMovedSiteChecks(rName),
			},
		},
	})
}

// testAccAiProviderTargetFullChecks asserts the full-option fixture at
// create: the path and rewrite pairs, priority 200 (above pangolin_target's
// 1-100 ceiling: provider targets allow 1-1000), and the health check with
// its headers.
func testAccAiProviderTargetFullChecks(rName string) []statecheck.StateCheck {
	hostname := fmt.Sprintf("llm-%s.example.com", rName)

	return []statecheck.StateCheck{
		statecheck.CompareValuePairs("pangolin_ai_provider_target.test", tfjsonpath.New("provider_id"), "pangolin_ai_provider.test", tfjsonpath.New("id"), compare.ValuesSame()),
		statecheck.CompareValuePairs("pangolin_ai_provider_target.test", tfjsonpath.New("site_id"), "pangolin_site.test", tfjsonpath.New("id"), compare.ValuesSame()),
		// ip accepts hostnames, not just IPs.
		statecheck.ExpectKnownValue("pangolin_ai_provider_target.test", tfjsonpath.New("ip"), knownvalue.StringExact(hostname)),
		statecheck.ExpectKnownValue("pangolin_ai_provider_target.test", tfjsonpath.New("port"), knownvalue.Int32Exact(443)),
		statecheck.ExpectKnownValue("pangolin_ai_provider_target.test", tfjsonpath.New("method"), knownvalue.StringExact("https")),
		statecheck.ExpectKnownValue("pangolin_ai_provider_target.test", tfjsonpath.New("enabled"), knownvalue.Bool(true)),
		statecheck.ExpectKnownValue("pangolin_ai_provider_target.test", tfjsonpath.New("path"), knownvalue.StringExact("/v1")),
		statecheck.ExpectKnownValue("pangolin_ai_provider_target.test", tfjsonpath.New("path_match_type"), knownvalue.StringExact("prefix")),
		statecheck.ExpectKnownValue("pangolin_ai_provider_target.test", tfjsonpath.New("rewrite_path"), knownvalue.StringExact("/backend/v1")),
		statecheck.ExpectKnownValue("pangolin_ai_provider_target.test", tfjsonpath.New("rewrite_path_type"), knownvalue.StringExact("prefix")),
		statecheck.ExpectKnownValue("pangolin_ai_provider_target.test", tfjsonpath.New("priority"), knownvalue.Int32Exact(200)),
		statecheck.ExpectKnownValue("pangolin_ai_provider_target.test", tfjsonpath.New("internal_port"), knownvalue.NotNull()),
		statecheck.ExpectKnownValue("pangolin_ai_provider_target.test", tfjsonpath.New("hc_health"), knownvalue.StringRegexp(hcHealthDomain)),
		statecheck.ExpectKnownValue("pangolin_ai_provider_target.test", tfjsonpath.New("id"), knownvalue.NotNull()),
		statecheck.ExpectKnownValue("pangolin_ai_provider_target.test", tfjsonpath.New("health_check").AtMapKey("enabled"), knownvalue.Bool(true)),
		statecheck.ExpectKnownValue("pangolin_ai_provider_target.test", tfjsonpath.New("health_check").AtMapKey("hostname"), knownvalue.StringExact(hostname)),
		statecheck.ExpectKnownValue("pangolin_ai_provider_target.test", tfjsonpath.New("health_check").AtMapKey("port"), knownvalue.Int32Exact(443)),
		statecheck.ExpectKnownValue("pangolin_ai_provider_target.test", tfjsonpath.New("health_check").AtMapKey("path"), knownvalue.StringExact("/health")),
		statecheck.ExpectKnownValue("pangolin_ai_provider_target.test", tfjsonpath.New("health_check").AtMapKey("scheme"), knownvalue.StringExact("https")),
		statecheck.ExpectKnownValue("pangolin_ai_provider_target.test", tfjsonpath.New("health_check").AtMapKey("headers"), knownvalue.ListSizeExact(1)),
		statecheck.ExpectKnownValue("pangolin_ai_provider_target.test", tfjsonpath.New("health_check").AtMapKey("headers"), listContains(knownvalue.ObjectPartial(map[string]knownvalue.Check{
			"name":  knownvalue.StringExact("X-Health"),
			"value": knownvalue.StringExact("probe"),
		}))),
	}
}

// testAccAiProviderTargetFullUpdatedChecks asserts the in-place update: the
// method, enabled flag, both pairs, the priority, and the edited health
// check path. The health check headers must survive the update too: the
// server retains omitted nullable fields, so the provider resends the whole
// health-check block, sending explicit nulls for fields the plan drops.
func testAccAiProviderTargetFullUpdatedChecks(rName string) []statecheck.StateCheck {
	hostname := fmt.Sprintf("llm-%s.example.com", rName)

	return []statecheck.StateCheck{
		statecheck.CompareValuePairs("pangolin_ai_provider_target.test", tfjsonpath.New("provider_id"), "pangolin_ai_provider.test", tfjsonpath.New("id"), compare.ValuesSame()),
		statecheck.CompareValuePairs("pangolin_ai_provider_target.test", tfjsonpath.New("site_id"), "pangolin_site.test", tfjsonpath.New("id"), compare.ValuesSame()),
		statecheck.ExpectKnownValue("pangolin_ai_provider_target.test", tfjsonpath.New("ip"), knownvalue.StringExact(hostname)),
		statecheck.ExpectKnownValue("pangolin_ai_provider_target.test", tfjsonpath.New("port"), knownvalue.Int32Exact(443)),
		statecheck.ExpectKnownValue("pangolin_ai_provider_target.test", tfjsonpath.New("method"), knownvalue.StringExact("http")),
		statecheck.ExpectKnownValue("pangolin_ai_provider_target.test", tfjsonpath.New("enabled"), knownvalue.Bool(false)),
		statecheck.ExpectKnownValue("pangolin_ai_provider_target.test", tfjsonpath.New("path"), knownvalue.StringExact("/v2")),
		statecheck.ExpectKnownValue("pangolin_ai_provider_target.test", tfjsonpath.New("path_match_type"), knownvalue.StringExact("exact")),
		statecheck.ExpectKnownValue("pangolin_ai_provider_target.test", tfjsonpath.New("rewrite_path"), knownvalue.StringExact("/backend/v2")),
		statecheck.ExpectKnownValue("pangolin_ai_provider_target.test", tfjsonpath.New("rewrite_path_type"), knownvalue.StringExact("exact")),
		statecheck.ExpectKnownValue("pangolin_ai_provider_target.test", tfjsonpath.New("priority"), knownvalue.Int32Exact(300)),
		statecheck.ExpectKnownValue("pangolin_ai_provider_target.test", tfjsonpath.New("internal_port"), knownvalue.NotNull()),
		statecheck.ExpectKnownValue("pangolin_ai_provider_target.test", tfjsonpath.New("hc_health"), knownvalue.StringRegexp(hcHealthDomain)),
		statecheck.ExpectKnownValue("pangolin_ai_provider_target.test", tfjsonpath.New("id"), knownvalue.NotNull()),
		statecheck.ExpectKnownValue("pangolin_ai_provider_target.test", tfjsonpath.New("health_check").AtMapKey("enabled"), knownvalue.Bool(true)),
		statecheck.ExpectKnownValue("pangolin_ai_provider_target.test", tfjsonpath.New("health_check").AtMapKey("path"), knownvalue.StringExact("/healthz")),
		statecheck.ExpectKnownValue("pangolin_ai_provider_target.test", tfjsonpath.New("health_check").AtMapKey("headers"), knownvalue.ListSizeExact(1)),
		statecheck.ExpectKnownValue("pangolin_ai_provider_target.test", tfjsonpath.New("health_check").AtMapKey("headers"), listContains(knownvalue.ObjectPartial(map[string]knownvalue.Check{
			"name":  knownvalue.StringExact("X-Health"),
			"value": knownvalue.StringExact("probe"),
		}))),
	}
}

// testAccAiProviderTargetFullMovedSiteChecks asserts the recreated target
// after the site_id replacement: same provider, new site, and the full
// attribute set carried over by the replacement create.
func testAccAiProviderTargetFullMovedSiteChecks(rName string) []statecheck.StateCheck {
	hostname := fmt.Sprintf("llm-%s.example.com", rName)

	return []statecheck.StateCheck{
		statecheck.CompareValuePairs("pangolin_ai_provider_target.test", tfjsonpath.New("provider_id"), "pangolin_ai_provider.test", tfjsonpath.New("id"), compare.ValuesSame()),
		// The replacement moved the target onto the second site.
		statecheck.CompareValuePairs("pangolin_ai_provider_target.test", tfjsonpath.New("site_id"), "pangolin_site.alt", tfjsonpath.New("id"), compare.ValuesSame()),
		statecheck.ExpectKnownValue("pangolin_ai_provider_target.test", tfjsonpath.New("ip"), knownvalue.StringExact(hostname)),
		statecheck.ExpectKnownValue("pangolin_ai_provider_target.test", tfjsonpath.New("port"), knownvalue.Int32Exact(443)),
		statecheck.ExpectKnownValue("pangolin_ai_provider_target.test", tfjsonpath.New("method"), knownvalue.StringExact("http")),
		statecheck.ExpectKnownValue("pangolin_ai_provider_target.test", tfjsonpath.New("enabled"), knownvalue.Bool(false)),
		statecheck.ExpectKnownValue("pangolin_ai_provider_target.test", tfjsonpath.New("path"), knownvalue.StringExact("/v2")),
		statecheck.ExpectKnownValue("pangolin_ai_provider_target.test", tfjsonpath.New("path_match_type"), knownvalue.StringExact("exact")),
		statecheck.ExpectKnownValue("pangolin_ai_provider_target.test", tfjsonpath.New("rewrite_path"), knownvalue.StringExact("/backend/v2")),
		statecheck.ExpectKnownValue("pangolin_ai_provider_target.test", tfjsonpath.New("rewrite_path_type"), knownvalue.StringExact("exact")),
		statecheck.ExpectKnownValue("pangolin_ai_provider_target.test", tfjsonpath.New("priority"), knownvalue.Int32Exact(300)),
		// The replacement target sits on a new site, so the server allocates
		// it a fresh internal port.
		statecheck.ExpectKnownValue("pangolin_ai_provider_target.test", tfjsonpath.New("internal_port"), knownvalue.NotNull()),
		statecheck.ExpectKnownValue("pangolin_ai_provider_target.test", tfjsonpath.New("hc_health"), knownvalue.StringRegexp(hcHealthDomain)),
		statecheck.ExpectKnownValue("pangolin_ai_provider_target.test", tfjsonpath.New("id"), knownvalue.NotNull()),
		statecheck.ExpectKnownValue("pangolin_ai_provider_target.test", tfjsonpath.New("health_check").AtMapKey("enabled"), knownvalue.Bool(true)),
		statecheck.ExpectKnownValue("pangolin_ai_provider_target.test", tfjsonpath.New("health_check").AtMapKey("path"), knownvalue.StringExact("/healthz")),
		statecheck.ExpectKnownValue("pangolin_ai_provider_target.test", tfjsonpath.New("health_check").AtMapKey("headers"), knownvalue.ListSizeExact(1)),
	}
}

// TestAccAiProviderTarget_OptionalRemoval pins the removal semantics the
// server's partial update forces: POST /target/{targetId} retains every
// omitted nullable field (only the health check's enabled flag and headers
// get clear-on-omission treatment). When a config drops an optional
// attribute and the provider omits it on the wire, state converges to the
// plan but the next refresh re-seeds the attribute from server residue,
// leaving a permanent diff. Each removal step pairs its state checks with an
// empty PostApplyPostRefresh plan — the harness already fails on a non-empty
// final plan; the explicit check documents the no-residue requirement, as in
// TestAccRule_Paging. The final step pins the other extreme:
// health_check.headers = [] is expressible and must land in state as an
// empty list, not a null.
func TestAccAiProviderTarget_OptionalRemoval(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("Acceptance tests skipped unless env 'TF_ACC' set")
	}

	// The provider and site fixture identities embed a random token so
	// parallel runs never share them.
	rName := testRandToken()

	// targetID pins the target's id across the create and removal steps so a
	// silent destroy+recreate cannot pass while the plan looks clean.
	targetID := statecheck.CompareValue(compare.ValuesSame())

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckGoneAfterDestroy("pangolin_ai_provider_target", testAccCheckAiProviderTargetGone),
		Steps: []resource.TestStep{
			{
				// Create and Read testing: the full option surface, reused
				// from the Full test.
				Config: testAccAiProviderTargetConfigFull(rName),
				ConfigStateChecks: append(testAccAiProviderTargetFullChecks(rName),
					targetID.AddStateValue("pangolin_ai_provider_target.test", tfjsonpath.New("id")),
				),
			},
			{
				// Removing one optional health-check field (path) while the
				// block stays: the field must land null in state, and the
				// refresh must not re-seed it from the retained server value.
				Config: testAccAiProviderTargetConfigRemovalNoHCPath(rName),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("pangolin_ai_provider_target.test", plancheck.ResourceActionUpdate),
					},
					PostApplyPostRefresh: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
				ConfigStateChecks: append(testAccAiProviderTargetRemovalNoHCPathChecks(rName),
					targetID.AddStateValue("pangolin_ai_provider_target.test", tfjsonpath.New("id")),
				),
			},
			{
				// Removing the whole health_check block: the server retains
				// hcHostname/hcPort on omission, so the provider must send
				// explicit nulls that clear them; otherwise the refresh
				// re-seeds the block and the plan churns forever.
				Config: testAccAiProviderTargetConfigRemovalNoHC(rName),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("pangolin_ai_provider_target.test", plancheck.ResourceActionUpdate),
					},
					PostApplyPostRefresh: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
				ConfigStateChecks: append(testAccAiProviderTargetRemovalNoHCChecks(rName),
					targetID.AddStateValue("pangolin_ai_provider_target.test", tfjsonpath.New("id")),
				),
			},
			{
				// Removing the path pair: a null pathMatchType forces the
				// server to null the rewrite pair too, so all four attributes
				// must land null and converge.
				Config: testAccAiProviderTargetConfigRemovalNoPathPair(rName),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("pangolin_ai_provider_target.test", plancheck.ResourceActionUpdate),
					},
					PostApplyPostRefresh: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
				ConfigStateChecks: append(testAccAiProviderTargetRemovalNoPathPairChecks(rName),
					targetID.AddStateValue("pangolin_ai_provider_target.test", tfjsonpath.New("id")),
				),
			},
			{
				// Re-adding the block with headers = []: the empty list is
				// the clear sentinel and must land in state as an empty list,
				// not a null, and the stored value must round-trip through
				// refresh into an empty plan.
				Config: testAccAiProviderTargetConfigRemovalEmptyHeaders(rName),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("pangolin_ai_provider_target.test", plancheck.ResourceActionUpdate),
					},
					PostApplyPostRefresh: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
				ConfigStateChecks: append(testAccAiProviderTargetRemovalEmptyHeadersChecks(rName),
					targetID.AddStateValue("pangolin_ai_provider_target.test", tfjsonpath.New("id")),
				),
			},
		},
	})
}

// testAccAiProviderTargetRemovalNoHCPathChecks asserts the block minus its
// optional path: the removed field must be null in state while the rest of
// the block survives.
func testAccAiProviderTargetRemovalNoHCPathChecks(rName string) []statecheck.StateCheck {
	hostname := fmt.Sprintf("llm-%s.example.com", rName)

	return []statecheck.StateCheck{
		statecheck.ExpectKnownValue("pangolin_ai_provider_target.test", tfjsonpath.New("health_check").AtMapKey("enabled"), knownvalue.Bool(true)),
		statecheck.ExpectKnownValue("pangolin_ai_provider_target.test", tfjsonpath.New("health_check").AtMapKey("hostname"), knownvalue.StringExact(hostname)),
		// The removed optional field must be null in state: the provider
		// sends an explicit null, the server clears it, and Read must not
		// re-seed it from the retained value.
		statecheck.ExpectKnownValue("pangolin_ai_provider_target.test", tfjsonpath.New("health_check").AtMapKey("path"), knownvalue.Null()),
		statecheck.ExpectKnownValue("pangolin_ai_provider_target.test", tfjsonpath.New("health_check").AtMapKey("scheme"), knownvalue.StringExact("https")),
		statecheck.ExpectKnownValue("pangolin_ai_provider_target.test", tfjsonpath.New("health_check").AtMapKey("headers"), knownvalue.ListSizeExact(1)),
		statecheck.ExpectKnownValue("pangolin_ai_provider_target.test", tfjsonpath.New("hc_health"), knownvalue.StringRegexp(hcHealthDomain)),
	}
}

// testAccAiProviderTargetRemovalNoHCChecks asserts the block is gone: the
// server retains hcHostname/hcPort on omission, so health_check is null in
// state only when the provider sent explicit nulls that cleared them. The
// path pair must survive the block removal untouched.
func testAccAiProviderTargetRemovalNoHCChecks(rName string) []statecheck.StateCheck {
	return []statecheck.StateCheck{
		statecheck.ExpectKnownValue("pangolin_ai_provider_target.test", tfjsonpath.New("health_check"), knownvalue.Null()),
		statecheck.ExpectKnownValue("pangolin_ai_provider_target.test", tfjsonpath.New("path"), knownvalue.StringExact("/v1")),
		statecheck.ExpectKnownValue("pangolin_ai_provider_target.test", tfjsonpath.New("path_match_type"), knownvalue.StringExact("prefix")),
		statecheck.ExpectKnownValue("pangolin_ai_provider_target.test", tfjsonpath.New("rewrite_path"), knownvalue.StringExact("/backend/v1")),
		statecheck.ExpectKnownValue("pangolin_ai_provider_target.test", tfjsonpath.New("rewrite_path_type"), knownvalue.StringExact("prefix")),
		statecheck.ExpectKnownValue("pangolin_ai_provider_target.test", tfjsonpath.New("hc_health"), knownvalue.StringRegexp(hcHealthDomain)),
	}
}

// testAccAiProviderTargetRemovalNoPathPairChecks asserts all four path
// attributes land null: a null pathMatchType forces the server to null the
// rewrite pair too. The untouched attributes must keep their values.
func testAccAiProviderTargetRemovalNoPathPairChecks(rName string) []statecheck.StateCheck {
	return []statecheck.StateCheck{
		statecheck.ExpectKnownValue("pangolin_ai_provider_target.test", tfjsonpath.New("path"), knownvalue.Null()),
		statecheck.ExpectKnownValue("pangolin_ai_provider_target.test", tfjsonpath.New("path_match_type"), knownvalue.Null()),
		statecheck.ExpectKnownValue("pangolin_ai_provider_target.test", tfjsonpath.New("rewrite_path"), knownvalue.Null()),
		statecheck.ExpectKnownValue("pangolin_ai_provider_target.test", tfjsonpath.New("rewrite_path_type"), knownvalue.Null()),
		// The health check stays removed from the previous step.
		statecheck.ExpectKnownValue("pangolin_ai_provider_target.test", tfjsonpath.New("health_check"), knownvalue.Null()),
		statecheck.ExpectKnownValue("pangolin_ai_provider_target.test", tfjsonpath.New("method"), knownvalue.StringExact("https")),
		statecheck.ExpectKnownValue("pangolin_ai_provider_target.test", tfjsonpath.New("enabled"), knownvalue.Bool(true)),
		statecheck.ExpectKnownValue("pangolin_ai_provider_target.test", tfjsonpath.New("priority"), knownvalue.Int32Exact(200)),
		statecheck.ExpectKnownValue("pangolin_ai_provider_target.test", tfjsonpath.New("hc_health"), knownvalue.StringRegexp(hcHealthDomain)),
	}
}

// testAccAiProviderTargetRemovalEmptyHeadersChecks asserts headers = []
// lands in state as an empty list, not a null: the provider sends the clear
// sentinel and Read decodes the stored value back to an empty list.
func testAccAiProviderTargetRemovalEmptyHeadersChecks(rName string) []statecheck.StateCheck {
	hostname := fmt.Sprintf("llm-%s.example.com", rName)

	return []statecheck.StateCheck{
		statecheck.ExpectKnownValue("pangolin_ai_provider_target.test", tfjsonpath.New("health_check").AtMapKey("enabled"), knownvalue.Bool(true)),
		statecheck.ExpectKnownValue("pangolin_ai_provider_target.test", tfjsonpath.New("health_check").AtMapKey("hostname"), knownvalue.StringExact(hostname)),
		// ListSizeExact(0) rejects both a null and a populated list: the
		// value must be an empty list.
		statecheck.ExpectKnownValue("pangolin_ai_provider_target.test", tfjsonpath.New("health_check").AtMapKey("headers"), knownvalue.ListSizeExact(0)),
		statecheck.ExpectKnownValue("pangolin_ai_provider_target.test", tfjsonpath.New("hc_health"), knownvalue.StringRegexp(hcHealthDomain)),
	}
}

// testAccAiProviderTargetConfigRemovalNoHCPath is the full-option fixture
// minus the health check's optional path: the block stays, only the field
// goes away.
func testAccAiProviderTargetConfigRemovalNoHCPath(rName string) string {
	return fmt.Sprintf(`
provider "pangolin" {
	base_url = %[1]q
	token    = %[2]q
}

resource "pangolin_ai_provider" "test" {
	org_id       = %[3]q
	name         = "AI Target Removal %[4]s"
	type         = "custom"
	routing_mode = "target"
	capabilities = ["openai_chat"]
}

resource "pangolin_site" "test" {
	name   = "ai-target-site-%[4]s"
	org_id = %[3]q
}

resource "pangolin_ai_provider_target" "test" {
	provider_id = pangolin_ai_provider.test.id
	site_id     = pangolin_site.test.id
	ip          = "llm-%[4]s.example.com"
	port        = 443
	method      = "https"
	enabled     = true

	path           = "/v1"
	path_match_type = "prefix"

	rewrite_path      = "/backend/v1"
	rewrite_path_type = "prefix"

	priority = 200

	health_check = {
		enabled  = true
		hostname = "llm-%[4]s.example.com"
		port     = 443
		scheme   = "https"

		# path deliberately removed from the block.

		headers = [
			{
				name  = "X-Health"
				value = "probe"
			}
		]
	}
}
`, testURL, testToken, testOrgID, rName)
}

// testAccAiProviderTargetConfigRemovalNoHC is the full-option fixture minus
// the whole health_check block.
func testAccAiProviderTargetConfigRemovalNoHC(rName string) string {
	return fmt.Sprintf(`
provider "pangolin" {
	base_url = %[1]q
	token    = %[2]q
}

resource "pangolin_ai_provider" "test" {
	org_id       = %[3]q
	name         = "AI Target Removal %[4]s"
	type         = "custom"
	routing_mode = "target"
	capabilities = ["openai_chat"]
}

resource "pangolin_site" "test" {
	name   = "ai-target-site-%[4]s"
	org_id = %[3]q
}

resource "pangolin_ai_provider_target" "test" {
	provider_id = pangolin_ai_provider.test.id
	site_id     = pangolin_site.test.id
	ip          = "llm-%[4]s.example.com"
	port        = 443
	method      = "https"
	enabled     = true

	path           = "/v1"
	path_match_type = "prefix"

	rewrite_path      = "/backend/v1"
	rewrite_path_type = "prefix"

	priority = 200
}
`, testURL, testToken, testOrgID, rName)
}

// testAccAiProviderTargetConfigRemovalNoPathPair is the full-option fixture
// minus both the health_check block (removed in the previous step) and the
// path and rewrite pairs.
func testAccAiProviderTargetConfigRemovalNoPathPair(rName string) string {
	return fmt.Sprintf(`
provider "pangolin" {
	base_url = %[1]q
	token    = %[2]q
}

resource "pangolin_ai_provider" "test" {
	org_id       = %[3]q
	name         = "AI Target Removal %[4]s"
	type         = "custom"
	routing_mode = "target"
	capabilities = ["openai_chat"]
}

resource "pangolin_site" "test" {
	name   = "ai-target-site-%[4]s"
	org_id = %[3]q
}

resource "pangolin_ai_provider_target" "test" {
	provider_id = pangolin_ai_provider.test.id
	site_id     = pangolin_site.test.id
	ip          = "llm-%[4]s.example.com"
	port        = 443
	method      = "https"
	enabled     = true

	priority = 200
}
`, testURL, testToken, testOrgID, rName)
}

// testAccAiProviderTargetConfigRemovalEmptyHeaders re-adds the health check
// block with headers = []: the empty list is the clear sentinel, distinct
// from an absent attribute.
func testAccAiProviderTargetConfigRemovalEmptyHeaders(rName string) string {
	return fmt.Sprintf(`
provider "pangolin" {
	base_url = %[1]q
	token    = %[2]q
}

resource "pangolin_ai_provider" "test" {
	org_id       = %[3]q
	name         = "AI Target Removal %[4]s"
	type         = "custom"
	routing_mode = "target"
	capabilities = ["openai_chat"]
}

resource "pangolin_site" "test" {
	name   = "ai-target-site-%[4]s"
	org_id = %[3]q
}

resource "pangolin_ai_provider_target" "test" {
	provider_id = pangolin_ai_provider.test.id
	site_id     = pangolin_site.test.id
	ip          = "llm-%[4]s.example.com"
	port        = 443
	method      = "https"
	enabled     = true

	priority = 200

	health_check = {
		enabled  = true
		hostname = "llm-%[4]s.example.com"
		port     = 443

		headers = []
	}
}
`, testURL, testToken, testOrgID, rName)
}

// TestAccAiProviderTarget_Multiple covers
// examples/resources/pangolin_ai_provider_target/resource_multiple.tf: two
// targets on one provider, priority-differentiated. The server does not
// upsert — each PUT creates one more target — and the differing ids prove
// both rows exist side by side.
func TestAccAiProviderTarget_Multiple(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("Acceptance tests skipped unless env 'TF_ACC' set")
	}

	// The provider and site fixture identities embed a random token so
	// parallel runs never share them.
	rName := testRandToken()

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckGoneAfterDestroy("pangolin_ai_provider_target", testAccCheckAiProviderTargetGone),
		Steps: []resource.TestStep{
			{
				Config: testAccAiProviderTargetConfigMultiple(rName),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.CompareValuePairs("pangolin_ai_provider_target.primary", tfjsonpath.New("provider_id"), "pangolin_ai_provider.test", tfjsonpath.New("id"), compare.ValuesSame()),
					statecheck.CompareValuePairs("pangolin_ai_provider_target.secondary", tfjsonpath.New("provider_id"), "pangolin_ai_provider.test", tfjsonpath.New("id"), compare.ValuesSame()),
					statecheck.CompareValuePairs("pangolin_ai_provider_target.primary", tfjsonpath.New("site_id"), "pangolin_site.test", tfjsonpath.New("id"), compare.ValuesSame()),
					statecheck.CompareValuePairs("pangolin_ai_provider_target.secondary", tfjsonpath.New("site_id"), "pangolin_site.test", tfjsonpath.New("id"), compare.ValuesSame()),
					statecheck.ExpectKnownValue("pangolin_ai_provider_target.primary", tfjsonpath.New("ip"), knownvalue.StringExact("10.0.0.10")),
					statecheck.ExpectKnownValue("pangolin_ai_provider_target.primary", tfjsonpath.New("port"), knownvalue.Int32Exact(8080)),
					statecheck.ExpectKnownValue("pangolin_ai_provider_target.primary", tfjsonpath.New("method"), knownvalue.StringExact("https")),
					statecheck.ExpectKnownValue("pangolin_ai_provider_target.primary", tfjsonpath.New("priority"), knownvalue.Int32Exact(500)),
					statecheck.ExpectKnownValue("pangolin_ai_provider_target.primary", tfjsonpath.New("id"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue("pangolin_ai_provider_target.secondary", tfjsonpath.New("ip"), knownvalue.StringExact("10.0.0.11")),
					statecheck.ExpectKnownValue("pangolin_ai_provider_target.secondary", tfjsonpath.New("port"), knownvalue.Int32Exact(8080)),
					statecheck.ExpectKnownValue("pangolin_ai_provider_target.secondary", tfjsonpath.New("method"), knownvalue.StringExact("https")),
					statecheck.ExpectKnownValue("pangolin_ai_provider_target.secondary", tfjsonpath.New("priority"), knownvalue.Int32Exact(100)),
					statecheck.ExpectKnownValue("pangolin_ai_provider_target.secondary", tfjsonpath.New("id"), knownvalue.NotNull()),
					// The server does not upsert: both PUTs created distinct
					// targets, so their ids must differ.
					statecheck.CompareValuePairs("pangolin_ai_provider_target.primary", tfjsonpath.New("id"), "pangolin_ai_provider_target.secondary", tfjsonpath.New("id"), compare.ValuesDiffer()),
				},
			},
		},
	})
}

// TestAccAiProviderTarget_Disappears deletes the target out-of-band between
// steps: Read must remove it from state (the non-empty plan proves it) and
// destroy must tolerate the DELETE answering 404 afterwards.
func TestAccAiProviderTarget_Disappears(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("Acceptance tests skipped unless env 'TF_ACC' set")
	}

	// The provider and site fixture identities embed a random token so
	// parallel runs never share them.
	rName := testRandToken()

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				// Create and Read testing. The out-of-band delete in the state
				// checks makes this step's final plan non-empty: the target
				// must be recreated. Disappears scenario:
				// https://developer.hashicorp.com/terraform/plugin/testing/testing-patterns#disappears-scenario
				Config: testAccAiProviderTargetConfigBasic(rName),
				ConfigStateChecks: append(testAccAiProviderTargetDisappearsChecks(),
					testAccDeleteOutOfBandStateCheck("pangolin_ai_provider_target", "pangolin_ai_provider_target.test", testAccDeleteAiProviderTargetOutOfBand),
				),
				ExpectNonEmptyPlan: true,
			},
			{
				// Recreate the target the out-of-band delete removed,
				// exercising the Read not-found path.
				Config:            testAccAiProviderTargetConfigBasic(rName),
				ConfigStateChecks: testAccAiProviderTargetDisappearsChecks(),
			},
		},
		// Destroy testing: the target must be verifiably absent from the API
		// afterwards, and a second DELETE answering 404 must not fail.
		CheckDestroy: testAccCheckGoneAfterDestroy("pangolin_ai_provider_target", testAccCheckAiProviderTargetGone),
	})
}

// testAccAiProviderTargetDisappearsChecks asserts the minimal fixture's
// attributes. The out-of-band delete is added only by the step that expects
// a non-empty plan afterwards.
func testAccAiProviderTargetDisappearsChecks() []statecheck.StateCheck {
	return []statecheck.StateCheck{
		statecheck.ExpectKnownValue("pangolin_ai_provider_target.test", tfjsonpath.New("ip"), knownvalue.StringExact("10.0.0.1")),
		statecheck.ExpectKnownValue("pangolin_ai_provider_target.test", tfjsonpath.New("port"), knownvalue.Int32Exact(8080)),
		statecheck.ExpectKnownValue("pangolin_ai_provider_target.test", tfjsonpath.New("id"), knownvalue.NotNull()),
	}
}

// testAccDeleteAiProviderTargetOutOfBand issues the DELETE a non-Terraform
// actor would issue for the target held in state: the target's own id, the
// same bare integer the generic /target/{targetId} route addresses.
func testAccDeleteAiProviderTargetOutOfBand(ctx context.Context, id string, attributes map[string]string) error {
	own, err := strconv.ParseInt(id, 10, 64)
	if err != nil {
		return fmt.Errorf("AI provider target id %q is not an integer", id)
	}

	return client.NewClient(testURL, testToken).DeleteTarget(ctx, own)
}

// testAccCheckAiProviderTargetGone asks the API for the target and returns
// nil only when the lookup answers not-found, proving destroy actually
// removed it.
func testAccCheckAiProviderTargetGone(id string, attributes map[string]string) error {
	own, err := strconv.ParseInt(id, 10, 64)
	if err != nil {
		return fmt.Errorf("AI provider target id %q is not an integer", id)
	}

	c := client.NewClient(testURL, testToken)
	if _, err := c.GetTarget(context.Background(), own); err == nil {
		return fmt.Errorf("AI provider target %q still exists on the API", id)
	} else if !client.IsNotFound(err) {
		return err
	}

	return nil
}

// TestAccAiProviderTarget_ValidationExpectError pins the two rejection
// paths: the plan-time AlsoRequires pair (path without its paired
// path_match_type) and the server precondition that only target-routed
// providers accept targets.
func TestAccAiProviderTarget_ValidationExpectError(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("Acceptance tests skipped unless env 'TF_ACC' set")
	}

	// The provider and site fixture identities embed a random token so
	// parallel runs never share them.
	rName := testRandToken()

	// The AlsoRequires validator emits: Attribute "path_match_type" must be
	// specified when "path" is specified.
	alsoRequiresError := regexp.MustCompile(`must be specified when "path" is specified`)
	// The create-target router rejects providers that are not in target
	// routing mode before it looks at anything else.
	routingModeError := regexp.MustCompile(`(?i)must use target routing mode`)

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		// No target instance may survive either failed step.
		CheckDestroy: testAccCheckGoneAfterDestroy("pangolin_ai_provider_target", testAccCheckAiProviderTargetGone),
		Steps: []resource.TestStep{
			{
				// path without path_match_type must fail at plan time,
				// before the provider ever calls the API.
				Config:      testAccAiProviderTargetConfigPathWithoutMatchType(rName),
				ExpectError: alsoRequiresError,
			},
			{
				// A url-routed provider rejects its targets at apply time
				// with the server's routing-mode error.
				Config:      testAccAiProviderTargetConfigURLRoutedProvider(rName),
				ExpectError: routingModeError,
			},
		},
	})
}

// testAccAiProviderTargetConfigBasic mirrors the minimal example in
// examples/resources/pangolin_ai_provider_target/resource.tf: a custom
// provider in target routing mode (the server clears upstream_url for
// target-routed providers, so none is set) and a target carrying only the
// required attributes.
func testAccAiProviderTargetConfigBasic(rName string) string {
	return fmt.Sprintf(`
provider "pangolin" {
	base_url = %[1]q
	token    = %[2]q
}

resource "pangolin_ai_provider" "test" {
	org_id       = %[3]q
	name         = "AI Target Basic %[4]s"
	type         = "custom"
	routing_mode = "target"
	capabilities = ["openai_chat"]
}

resource "pangolin_site" "test" {
	name   = "ai-target-site-%[4]s"
	org_id = %[3]q
}

resource "pangolin_ai_provider_target" "test" {
	provider_id = pangolin_ai_provider.test.id
	site_id     = pangolin_site.test.id
	ip          = "10.0.0.1"
	port        = 8080
}
`, testURL, testToken, testOrgID, rName)
}

// testAccAiProviderTargetConfigFull mirrors the full-option example in
// examples/resources/pangolin_ai_provider_target/resource_full.tf. The ip
// is a hostname: the attribute accepts hostnames, not just IPs.
func testAccAiProviderTargetConfigFull(rName string) string {
	return fmt.Sprintf(`
provider "pangolin" {
	base_url = %[1]q
	token    = %[2]q
}

resource "pangolin_ai_provider" "test" {
	org_id       = %[3]q
	name         = "AI Target Full %[4]s"
	type         = "custom"
	routing_mode = "target"
	capabilities = ["openai_chat"]
}

resource "pangolin_site" "test" {
	name   = "ai-target-site-%[4]s"
	org_id = %[3]q
}

resource "pangolin_ai_provider_target" "test" {
	provider_id = pangolin_ai_provider.test.id
	site_id     = pangolin_site.test.id
	ip          = "llm-%[4]s.example.com"
	port        = 443
	method      = "https"
	enabled     = true

	path           = "/v1"
	path_match_type = "prefix"

	rewrite_path      = "/backend/v1"
	rewrite_path_type = "prefix"

	# Higher priority wins when several targets match a request. 200 also
	# pins the wider 1-1000 range provider targets allow.
	priority = 200

	health_check = {
		enabled  = true
		hostname = "llm-%[4]s.example.com"
		port     = 443
		path     = "/health"
		scheme   = "https"

		headers = [
			{
				name  = "X-Health"
				value = "probe"
			}
		]
	}
}
`, testURL, testToken, testOrgID, rName)
}

// testAccAiProviderTargetConfigFullUpdated flips every mutable attribute in
// place; provider_id and site_id stay put, so the plan must be an update.
func testAccAiProviderTargetConfigFullUpdated(rName string) string {
	return fmt.Sprintf(`
provider "pangolin" {
	base_url = %[1]q
	token    = %[2]q
}

resource "pangolin_ai_provider" "test" {
	org_id       = %[3]q
	name         = "AI Target Full %[4]s"
	type         = "custom"
	routing_mode = "target"
	capabilities = ["openai_chat"]
}

resource "pangolin_site" "test" {
	name   = "ai-target-site-%[4]s"
	org_id = %[3]q
}

resource "pangolin_ai_provider_target" "test" {
	provider_id = pangolin_ai_provider.test.id
	site_id     = pangolin_site.test.id
	ip          = "llm-%[4]s.example.com"
	port        = 443
	method      = "http"
	enabled     = false

	path           = "/v2"
	path_match_type = "exact"

	rewrite_path      = "/backend/v2"
	rewrite_path_type = "exact"

	priority = 300

	health_check = {
		enabled  = true
		hostname = "llm-%[4]s.example.com"
		port     = 443
		path     = "/healthz"
		scheme   = "https"

		headers = [
			{
				name  = "X-Health"
				value = "probe"
			}
		]
	}
}
`, testURL, testToken, testOrgID, rName)
}

// testAccAiProviderTargetConfigFullMovedSite keeps the updated attribute
// set and moves the target onto a second site: site_id is RequiresReplace,
// so the plan must be a replacement rather than an update.
func testAccAiProviderTargetConfigFullMovedSite(rName string) string {
	return fmt.Sprintf(`
provider "pangolin" {
	base_url = %[1]q
	token    = %[2]q
}

resource "pangolin_ai_provider" "test" {
	org_id       = %[3]q
	name         = "AI Target Full %[4]s"
	type         = "custom"
	routing_mode = "target"
	capabilities = ["openai_chat"]
}

resource "pangolin_site" "test" {
	name   = "ai-target-site-%[4]s"
	org_id = %[3]q
}

resource "pangolin_site" "alt" {
	name   = "ai-target-alt-site-%[4]s"
	org_id = %[3]q
}

resource "pangolin_ai_provider_target" "test" {
	provider_id = pangolin_ai_provider.test.id
	site_id     = pangolin_site.alt.id
	ip          = "llm-%[4]s.example.com"
	port        = 443
	method      = "http"
	enabled     = false

	path           = "/v2"
	path_match_type = "exact"

	rewrite_path      = "/backend/v2"
	rewrite_path_type = "exact"

	priority = 300

	health_check = {
		enabled  = true
		hostname = "llm-%[4]s.example.com"
		port     = 443
		path     = "/healthz"
		scheme   = "https"

		headers = [
			{
				name  = "X-Health"
				value = "probe"
			}
		]
	}
}
`, testURL, testToken, testOrgID, rName)
}

// testAccAiProviderTargetConfigMultiple mirrors
// examples/resources/pangolin_ai_provider_target/resource_multiple.tf: two
// targets on one provider, priority-differentiated.
func testAccAiProviderTargetConfigMultiple(rName string) string {
	return fmt.Sprintf(`
provider "pangolin" {
	base_url = %[1]q
	token    = %[2]q
}

resource "pangolin_ai_provider" "test" {
	org_id       = %[3]q
	name         = "AI Target Multiple %[4]s"
	type         = "custom"
	routing_mode = "target"
	capabilities = ["openai_chat"]
}

resource "pangolin_site" "test" {
	name   = "ai-target-site-%[4]s"
	org_id = %[3]q
}

resource "pangolin_ai_provider_target" "primary" {
	provider_id = pangolin_ai_provider.test.id
	site_id     = pangolin_site.test.id
	ip          = "10.0.0.10"
	port        = 8080
	priority    = 500
}

resource "pangolin_ai_provider_target" "secondary" {
	provider_id = pangolin_ai_provider.test.id
	site_id     = pangolin_site.test.id
	ip          = "10.0.0.11"
	port        = 8080
	priority    = 100
}
`, testURL, testToken, testOrgID, rName)
}

// testAccAiProviderTargetConfigPathWithoutMatchType sets path without its
// paired path_match_type: the AlsoRequires pair must reject the config at
// plan time.
func testAccAiProviderTargetConfigPathWithoutMatchType(rName string) string {
	return fmt.Sprintf(`
provider "pangolin" {
	base_url = %[1]q
	token    = %[2]q
}

resource "pangolin_ai_provider" "test" {
	org_id       = %[3]q
	name         = "AI Target Validation %[4]s"
	type         = "custom"
	routing_mode = "target"
	capabilities = ["openai_chat"]
}

resource "pangolin_site" "test" {
	name   = "ai-target-site-%[4]s"
	org_id = %[3]q
}

resource "pangolin_ai_provider_target" "test" {
	provider_id = pangolin_ai_provider.test.id
	site_id     = pangolin_site.test.id
	ip          = "10.0.0.1"
	port        = 8080
	path        = "/v1"
	# path_match_type deliberately missing: the pair is also required.
}
`, testURL, testToken, testOrgID, rName)
}

// testAccAiProviderTargetConfigURLRoutedProvider pairs a url-routed custom
// provider with a target: the create-target router must reject it with the
// server's routing-mode error before any target row is created. Url-routed
// providers require an upstream URL, which the test server DNS-resolves at
// create, so use the resolvable domain the fixture grant probes with.
func testAccAiProviderTargetConfigURLRoutedProvider(rName string) string {
	return fmt.Sprintf(`
provider "pangolin" {
	base_url = %[1]q
	token    = %[2]q
}

resource "pangolin_ai_provider" "test" {
	org_id       = %[3]q
	name         = "AI Target URL Routed %[4]s"
	type         = "custom"
	routing_mode = "url"
	upstream_url = "https://example.com/v1"
	capabilities = ["openai_chat"]
}

resource "pangolin_site" "test" {
	name   = "ai-target-site-%[4]s"
	org_id = %[3]q
}

resource "pangolin_ai_provider_target" "test" {
	provider_id = pangolin_ai_provider.test.id
	site_id     = pangolin_site.test.id
	ip          = "10.0.0.1"
	port        = 8080
}
`, testURL, testToken, testOrgID, rName)
}
