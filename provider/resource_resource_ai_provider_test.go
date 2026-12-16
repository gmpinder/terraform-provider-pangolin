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
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
)

// resourceAiProviderIDShape pins the id contract of the pair-keyed
// attachment: attachments have no server-side id, so the id attribute is the
// composite "<resource_id>/<provider_id>" string — the same identifier the
// import step feeds back, so ImportStateVerify passes with it. The
// digits-only halves follow the same dialect as pangolin_rule's
// resource_id/rule_id import identifier.
var resourceAiProviderIDShape = regexp.MustCompile(`^\d+/\d+$`)

// TestAccResourceAiProvider_Basic covers the minimal signed-off example in
// examples/resources/pangolin_resource_ai_provider/resource.tf: an
// inherit-mode attachment on an inference resource. The minimal fixture
// configures nothing optional, so access_mode must land in its "inherit"
// default and enabled in its true default, and the four computed echoes
// (provider_name, provider_type, provider_nice_id, provider_enabled) must
// mirror the attached provider. The import step pins the import identifier
// from examples/resources/pangolin_resource_ai_provider/import-by-string-id.tf:
// the composite "<resource_id>/<provider_id>".
func TestAccResourceAiProvider_Basic(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("Acceptance tests skipped unless env 'TF_ACC' set")
	}

	// The fixture identities embed a random token so parallel runs never
	// share them.
	rName := testRandToken()

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		// Destroy testing: every attachment must be verifiably detached from
		// the API afterwards.
		CheckDestroy: testAccCheckGoneAfterDestroy("pangolin_resource_ai_provider", testAccCheckResourceAiProviderGone),
		Steps: []resource.TestStep{
			{
				Config:            testAccResourceAiProviderConfigBasic(rName),
				ConfigStateChecks: testAccResourceAiProviderBasicChecks(),
			},
			{
				// Import testing: the attachment has no server-side id, so the
				// identifier is the composite "<resource_id>/<provider_id>"
				// documented in import-by-string-id.tf. The docs example
				// imports the parents first so their ids are known rather than
				// unknown; here both parents are already in state from the
				// create step, so their ids are known and the attachment's
				// RequiresReplace modifiers cannot fire on the imported state.
				// ImportStateVerify passes only when the composite id
				// round-trips — the imported instance's id equals the state id
				// — and the follow-up Read (the list filtered by provider_id)
				// seeds every other attribute, echoes included; nothing is
				// ignored.
				ResourceName:      "pangolin_resource_ai_provider.test",
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateIdFunc: testAccResourceAiProviderImportIdentifier("pangolin_resource_ai_provider.test"),
			},
		},
	})
}

// testAccResourceAiProviderBasicChecks asserts the minimal fixture: nothing
// optional is configured, so access_mode lands in its "inherit" default and
// enabled in its true default, the pair attributes echo the parents' ids, and
// the four computed echoes mirror the attached provider.
func testAccResourceAiProviderBasicChecks() []statecheck.StateCheck {
	return []statecheck.StateCheck{
		statecheck.CompareValuePairs("pangolin_resource_ai_provider.test", tfjsonpath.New("resource_id"), "pangolin_resource.test", tfjsonpath.New("id"), compare.ValuesSame()),
		statecheck.CompareValuePairs("pangolin_resource_ai_provider.test", tfjsonpath.New("provider_id"), "pangolin_ai_provider.test", tfjsonpath.New("id"), compare.ValuesSame()),
		// access_mode is unset in the config: it lands in its "inherit"
		// default, so the attachment uses the provider's own model lists.
		statecheck.ExpectKnownValue("pangolin_resource_ai_provider.test", tfjsonpath.New("access_mode"), knownvalue.StringExact("inherit")),
		statecheck.ExpectKnownValue("pangolin_resource_ai_provider.test", tfjsonpath.New("enabled"), knownvalue.Bool(true)),
		// The computed echoes mirror the attached provider. provider_enabled
		// is the provider's own enabled flag, distinct from the attachment's
		// enabled.
		statecheck.CompareValuePairs("pangolin_resource_ai_provider.test", tfjsonpath.New("provider_name"), "pangolin_ai_provider.test", tfjsonpath.New("name"), compare.ValuesSame()),
		statecheck.ExpectKnownValue("pangolin_resource_ai_provider.test", tfjsonpath.New("provider_type"), knownvalue.StringExact("openai")),
		statecheck.CompareValuePairs("pangolin_resource_ai_provider.test", tfjsonpath.New("provider_nice_id"), "pangolin_ai_provider.test", tfjsonpath.New("nice_id"), compare.ValuesSame()),
		statecheck.ExpectKnownValue("pangolin_resource_ai_provider.test", tfjsonpath.New("provider_enabled"), knownvalue.Bool(true)),
		// No server-side id exists: the id attribute is the composite
		// <resource_id>/<provider_id> pair, the import identifier itself.
		statecheck.ExpectKnownValue("pangolin_resource_ai_provider.test", tfjsonpath.New("id"), knownvalue.StringRegexp(resourceAiProviderIDShape)),
	}
}

// TestAccResourceAiProvider_Select covers
// examples/resources/pangolin_resource_ai_provider/resource_select.tf:
// access_mode = "select" attaches cleanly with no model subset configured —
// the resource serves its own chosen subset of the provider's catalog, and
// the attachment only declares the mode.
func TestAccResourceAiProvider_Select(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("Acceptance tests skipped unless env 'TF_ACC' set")
	}

	// The fixture identities embed a random token so parallel runs never
	// share them.
	rName := testRandToken()

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckGoneAfterDestroy("pangolin_resource_ai_provider", testAccCheckResourceAiProviderGone),
		Steps: []resource.TestStep{
			{
				Config:            testAccResourceAiProviderConfigSelect(rName),
				ConfigStateChecks: testAccResourceAiProviderSelectChecks(),
			},
		},
	})
}

// testAccResourceAiProviderSelectChecks asserts the select-mode fixture: the
// configured access_mode lands verbatim, the attachment is enabled by
// default, and the pair attributes and type echo still hold.
func testAccResourceAiProviderSelectChecks() []statecheck.StateCheck {
	return []statecheck.StateCheck{
		statecheck.CompareValuePairs("pangolin_resource_ai_provider.test", tfjsonpath.New("resource_id"), "pangolin_resource.test", tfjsonpath.New("id"), compare.ValuesSame()),
		statecheck.CompareValuePairs("pangolin_resource_ai_provider.test", tfjsonpath.New("provider_id"), "pangolin_ai_provider.test", tfjsonpath.New("id"), compare.ValuesSame()),
		statecheck.ExpectKnownValue("pangolin_resource_ai_provider.test", tfjsonpath.New("access_mode"), knownvalue.StringExact("select")),
		statecheck.ExpectKnownValue("pangolin_resource_ai_provider.test", tfjsonpath.New("enabled"), knownvalue.Bool(true)),
		statecheck.ExpectKnownValue("pangolin_resource_ai_provider.test", tfjsonpath.New("provider_type"), knownvalue.StringExact("openai")),
		statecheck.ExpectKnownValue("pangolin_resource_ai_provider.test", tfjsonpath.New("id"), knownvalue.StringRegexp(resourceAiProviderIDShape)),
	}
}

// TestAccResourceAiProvider_Disabled covers
// examples/resources/pangolin_resource_ai_provider/resource_disabled.tf: an
// attachment stored with enabled = false. The attachment applies and
// round-trips while disabled, and flipping enabled back to true updates in
// place — neither flag forces a replacement. provider_enabled mirrors the
// provider's own enabled flag throughout: the provider itself stays enabled
// even while the attachment is disabled.
func TestAccResourceAiProvider_Disabled(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("Acceptance tests skipped unless env 'TF_ACC' set")
	}

	// The fixture identities embed a random token so parallel runs never
	// share them.
	rName := testRandToken()

	// attachmentID pins the composite id across the create and flip steps.
	// The composite id is derived from the unchanged pair, so it cannot tell
	// an in-place update from a silent destroy+recreate on its own; the
	// PreApply plan check below is the in-place guard.
	attachmentID := statecheck.CompareValue(compare.ValuesSame())

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckGoneAfterDestroy("pangolin_resource_ai_provider", testAccCheckResourceAiProviderGone),
		Steps: []resource.TestStep{
			{
				Config:            testAccResourceAiProviderConfigDisabled(rName),
				ConfigStateChecks: append(testAccResourceAiProviderDisabledChecks(), attachmentID.AddStateValue("pangolin_resource_ai_provider.test", tfjsonpath.New("id"))),
			},
			{
				// Flip the attachment's enabled flag back to true in place.
				Config: testAccResourceAiProviderConfigDisabledUpdated(rName),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("pangolin_resource_ai_provider.test", plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: append(testAccResourceAiProviderDisabledUpdatedChecks(), attachmentID.AddStateValue("pangolin_resource_ai_provider.test", tfjsonpath.New("id"))),
			},
		},
	})
}

// testAccResourceAiProviderDisabledChecks asserts the disabled fixture: the
// attachment is stored disabled while the provider it points at stays
// enabled.
func testAccResourceAiProviderDisabledChecks() []statecheck.StateCheck {
	return []statecheck.StateCheck{
		statecheck.CompareValuePairs("pangolin_resource_ai_provider.test", tfjsonpath.New("resource_id"), "pangolin_resource.test", tfjsonpath.New("id"), compare.ValuesSame()),
		statecheck.CompareValuePairs("pangolin_resource_ai_provider.test", tfjsonpath.New("provider_id"), "pangolin_ai_provider.test", tfjsonpath.New("id"), compare.ValuesSame()),
		statecheck.ExpectKnownValue("pangolin_resource_ai_provider.test", tfjsonpath.New("access_mode"), knownvalue.StringExact("inherit")),
		// The attachment is stored disabled.
		statecheck.ExpectKnownValue("pangolin_resource_ai_provider.test", tfjsonpath.New("enabled"), knownvalue.Bool(false)),
		// provider_enabled mirrors the provider's own enabled flag: the
		// provider itself stays enabled even though the attachment is disabled.
		statecheck.ExpectKnownValue("pangolin_resource_ai_provider.test", tfjsonpath.New("provider_enabled"), knownvalue.Bool(true)),
	}
}

// testAccResourceAiProviderDisabledUpdatedChecks asserts the flipped
// attachment: enabled is true again and both flags still tell them apart.
func testAccResourceAiProviderDisabledUpdatedChecks() []statecheck.StateCheck {
	return []statecheck.StateCheck{
		statecheck.ExpectKnownValue("pangolin_resource_ai_provider.test", tfjsonpath.New("enabled"), knownvalue.Bool(true)),
		statecheck.ExpectKnownValue("pangolin_resource_ai_provider.test", tfjsonpath.New("provider_enabled"), knownvalue.Bool(true)),
	}
}

// TestAccResourceAiProvider_Multiple covers
// examples/resources/pangolin_resource_ai_provider/resource_multiple.tf: two
// attachments on one inference resource, each an independent state entry. The
// set endpoint replaces the whole attachment list, so updating one attachment
// must preserve the other: flipping the secondary attachment updates it in
// place while the primary keeps its own access_mode, enabled flag, echoes,
// and id untouched. The two composite ids differ because the pair's
// provider_id half differs.
func TestAccResourceAiProvider_Multiple(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("Acceptance tests skipped unless env 'TF_ACC' set")
	}

	// The fixture identities embed a random token so parallel runs never
	// share them.
	rName := testRandToken()

	// The two ids pin each attachment across the create and flip steps. Like
	// everywhere else in this suite, the composite id cannot detect a
	// replacement on its own; the PreApply plan check is the in-place guard.
	primaryID := statecheck.CompareValue(compare.ValuesSame())
	secondaryID := statecheck.CompareValue(compare.ValuesSame())

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckGoneAfterDestroy("pangolin_resource_ai_provider", testAccCheckResourceAiProviderGone),
		Steps: []resource.TestStep{
			{
				Config: testAccResourceAiProviderConfigMultiple(rName),
				ConfigStateChecks: append(testAccResourceAiProviderMultipleChecks(),
					primaryID.AddStateValue("pangolin_resource_ai_provider.primary", tfjsonpath.New("id")),
					secondaryID.AddStateValue("pangolin_resource_ai_provider.secondary", tfjsonpath.New("id")),
				),
			},
			{
				// Flip the secondary attachment's enabled flag in place; the
				// read-modify-write through the set endpoint must resend the
				// primary attachment untouched.
				Config: testAccResourceAiProviderConfigMultipleUpdated(rName),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("pangolin_resource_ai_provider.secondary", plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: append(testAccResourceAiProviderMultipleUpdatedChecks(),
					primaryID.AddStateValue("pangolin_resource_ai_provider.primary", tfjsonpath.New("id")),
					secondaryID.AddStateValue("pangolin_resource_ai_provider.secondary", tfjsonpath.New("id")),
				),
			},
		},
	})
}

// testAccResourceAiProviderMultipleChecks asserts both attachments at create:
// each pair attribute points at its own parent and provider, the type echoes
// differ (openai primary, anthropic secondary), and the composite ids differ
// because the provider_id halves differ.
func testAccResourceAiProviderMultipleChecks() []statecheck.StateCheck {
	return []statecheck.StateCheck{
		statecheck.CompareValuePairs("pangolin_resource_ai_provider.primary", tfjsonpath.New("resource_id"), "pangolin_resource.test", tfjsonpath.New("id"), compare.ValuesSame()),
		statecheck.CompareValuePairs("pangolin_resource_ai_provider.secondary", tfjsonpath.New("resource_id"), "pangolin_resource.test", tfjsonpath.New("id"), compare.ValuesSame()),
		statecheck.CompareValuePairs("pangolin_resource_ai_provider.primary", tfjsonpath.New("provider_id"), "pangolin_ai_provider.primary", tfjsonpath.New("id"), compare.ValuesSame()),
		statecheck.CompareValuePairs("pangolin_resource_ai_provider.secondary", tfjsonpath.New("provider_id"), "pangolin_ai_provider.secondary", tfjsonpath.New("id"), compare.ValuesSame()),
		statecheck.ExpectKnownValue("pangolin_resource_ai_provider.primary", tfjsonpath.New("access_mode"), knownvalue.StringExact("inherit")),
		statecheck.ExpectKnownValue("pangolin_resource_ai_provider.primary", tfjsonpath.New("enabled"), knownvalue.Bool(true)),
		statecheck.ExpectKnownValue("pangolin_resource_ai_provider.primary", tfjsonpath.New("provider_type"), knownvalue.StringExact("openai")),
		statecheck.ExpectKnownValue("pangolin_resource_ai_provider.primary", tfjsonpath.New("id"), knownvalue.StringRegexp(resourceAiProviderIDShape)),
		statecheck.ExpectKnownValue("pangolin_resource_ai_provider.secondary", tfjsonpath.New("access_mode"), knownvalue.StringExact("inherit")),
		statecheck.ExpectKnownValue("pangolin_resource_ai_provider.secondary", tfjsonpath.New("enabled"), knownvalue.Bool(true)),
		statecheck.ExpectKnownValue("pangolin_resource_ai_provider.secondary", tfjsonpath.New("provider_type"), knownvalue.StringExact("anthropic")),
		statecheck.ExpectKnownValue("pangolin_resource_ai_provider.secondary", tfjsonpath.New("id"), knownvalue.StringRegexp(resourceAiProviderIDShape)),
		// The composite ids differ because the provider_id halves differ: the
		// pair keys the two attachments as distinct state entries.
		statecheck.CompareValuePairs("pangolin_resource_ai_provider.primary", tfjsonpath.New("id"), "pangolin_resource_ai_provider.secondary", tfjsonpath.New("id"), compare.ValuesDiffer()),
	}
}

// testAccResourceAiProviderMultipleUpdatedChecks asserts the sibling
// preservation after the secondary flip: the flipped attachment is disabled,
// and the primary keeps its access_mode, enabled flag, id, and echo — the
// read-modify-write through the set endpoint resent it untouched.
func testAccResourceAiProviderMultipleUpdatedChecks() []statecheck.StateCheck {
	return []statecheck.StateCheck{
		// The flipped attachment.
		statecheck.ExpectKnownValue("pangolin_resource_ai_provider.secondary", tfjsonpath.New("enabled"), knownvalue.Bool(false)),
		// The untouched sibling.
		statecheck.ExpectKnownValue("pangolin_resource_ai_provider.primary", tfjsonpath.New("access_mode"), knownvalue.StringExact("inherit")),
		statecheck.ExpectKnownValue("pangolin_resource_ai_provider.primary", tfjsonpath.New("enabled"), knownvalue.Bool(true)),
		statecheck.CompareValuePairs("pangolin_resource_ai_provider.primary", tfjsonpath.New("provider_name"), "pangolin_ai_provider.primary", tfjsonpath.New("name"), compare.ValuesSame()),
		statecheck.ExpectKnownValue("pangolin_resource_ai_provider.primary", tfjsonpath.New("provider_enabled"), knownvalue.Bool(true)),
	}
}

// TestAccResourceAiProvider_Update exercises the in-place update surface:
// access_mode inherit → select and the enabled flag flip together while the
// pair — and therefore the composite id — stays put. The PreApply plan check
// pins the update: a replacement would produce the identical composite id, so
// the id comparison alone cannot tell the two apart. The PostApplyPostRefresh
// empty-plan check pins convergence: the read-modify-write through the set
// endpoint persisted both changes, so the refresh re-reads them without churn.
func TestAccResourceAiProvider_Update(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("Acceptance tests skipped unless env 'TF_ACC' set")
	}

	// The fixture identities embed a random token so parallel runs never
	// share them.
	rName := testRandToken()

	// attachmentID pins the composite id across both steps; see the Disabled
	// test for why the plan check, not the id, is the in-place guard.
	attachmentID := statecheck.CompareValue(compare.ValuesSame())

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckGoneAfterDestroy("pangolin_resource_ai_provider", testAccCheckResourceAiProviderGone),
		Steps: []resource.TestStep{
			{
				Config: testAccResourceAiProviderConfigBasic(rName),
				ConfigStateChecks: append(testAccResourceAiProviderUpdateChecks(),
					attachmentID.AddStateValue("pangolin_resource_ai_provider.test", tfjsonpath.New("id")),
				),
			},
			{
				Config: testAccResourceAiProviderConfigUpdated(rName),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("pangolin_resource_ai_provider.test", plancheck.ResourceActionUpdate),
					},
					PostApplyPostRefresh: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
				ConfigStateChecks: append(testAccResourceAiProviderUpdatedChecks(),
					attachmentID.AddStateValue("pangolin_resource_ai_provider.test", tfjsonpath.New("id")),
				),
			},
		},
	})
}

// testAccResourceAiProviderUpdateChecks asserts the pre-update fixture:
// inherit mode, enabled, and the provider name echo in place.
func testAccResourceAiProviderUpdateChecks() []statecheck.StateCheck {
	return []statecheck.StateCheck{
		statecheck.ExpectKnownValue("pangolin_resource_ai_provider.test", tfjsonpath.New("access_mode"), knownvalue.StringExact("inherit")),
		statecheck.ExpectKnownValue("pangolin_resource_ai_provider.test", tfjsonpath.New("enabled"), knownvalue.Bool(true)),
		statecheck.CompareValuePairs("pangolin_resource_ai_provider.test", tfjsonpath.New("provider_name"), "pangolin_ai_provider.test", tfjsonpath.New("name"), compare.ValuesSame()),
	}
}

// testAccResourceAiProviderUpdatedChecks asserts the in-place update: the
// access mode flipped to select and the attachment disabled while the
// provider itself stayed enabled.
func testAccResourceAiProviderUpdatedChecks() []statecheck.StateCheck {
	return []statecheck.StateCheck{
		statecheck.ExpectKnownValue("pangolin_resource_ai_provider.test", tfjsonpath.New("access_mode"), knownvalue.StringExact("select")),
		statecheck.ExpectKnownValue("pangolin_resource_ai_provider.test", tfjsonpath.New("enabled"), knownvalue.Bool(false)),
		statecheck.ExpectKnownValue("pangolin_resource_ai_provider.test", tfjsonpath.New("provider_enabled"), knownvalue.Bool(true)),
	}
}

// testAccResourceAiProviderDisappearsChecks asserts the fixture's core
// attributes for the Disappears test. The out-of-band detach is added only by
// the step that expects a non-empty plan afterwards.
func testAccResourceAiProviderDisappearsChecks() []statecheck.StateCheck {
	return []statecheck.StateCheck{
		statecheck.CompareValuePairs("pangolin_resource_ai_provider.test", tfjsonpath.New("resource_id"), "pangolin_resource.test", tfjsonpath.New("id"), compare.ValuesSame()),
		statecheck.CompareValuePairs("pangolin_resource_ai_provider.test", tfjsonpath.New("provider_id"), "pangolin_ai_provider.test", tfjsonpath.New("id"), compare.ValuesSame()),
		statecheck.ExpectKnownValue("pangolin_resource_ai_provider.test", tfjsonpath.New("access_mode"), knownvalue.StringExact("inherit")),
		statecheck.ExpectKnownValue("pangolin_resource_ai_provider.test", tfjsonpath.New("enabled"), knownvalue.Bool(true)),
		statecheck.ExpectKnownValue("pangolin_resource_ai_provider.test", tfjsonpath.New("id"), knownvalue.StringRegexp(resourceAiProviderIDShape)),
	}
}

// TestAccResourceAiProvider_Disappears detaches the attachment out-of-band
// between steps via the remove endpoint: Read must remove it from state (the
// non-empty plan proves it) and destroy must tolerate the remove answering
// 404 "AI provider is not attached to this resource" afterwards. Removing the
// last attachment is allowed: the endpoint's description claims at least one
// provider must remain, but the upstream remove handler passes
// requireAtLeastOne:false, so the detach succeeds with an empty remainder.
func TestAccResourceAiProvider_Disappears(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("Acceptance tests skipped unless env 'TF_ACC' set")
	}

	// The fixture identities embed a random token so parallel runs never
	// share them.
	rName := testRandToken()

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				// Create and Read testing. The out-of-band detach in the state
				// checks makes this step's final plan non-empty: the attachment
				// must be recreated. Disappears scenario:
				// https://developer.hashicorp.com/terraform/plugin/testing/testing-patterns#disappears-scenario
				Config: testAccResourceAiProviderConfigBasic(rName),
				ConfigStateChecks: append(testAccResourceAiProviderDisappearsChecks(),
					testAccDeleteOutOfBandStateCheck("pangolin_resource_ai_provider", "pangolin_resource_ai_provider.test", testAccDeleteResourceAiProviderOutOfBand),
				),
				ExpectNonEmptyPlan: true,
			},
			{
				// Recreate the attachment the out-of-band detach removed,
				// exercising the Read not-found path. The set endpoint's
				// read-modify-write starts from the empty remainder the detach
				// left behind.
				Config:            testAccResourceAiProviderConfigBasic(rName),
				ConfigStateChecks: testAccResourceAiProviderDisappearsChecks(),
			},
		},
		// Destroy testing: the attachment must be verifiably detached from the
		// API afterwards, and a second remove answering 404 must not fail.
		CheckDestroy: testAccCheckGoneAfterDestroy("pangolin_resource_ai_provider", testAccCheckResourceAiProviderGone),
	})
}

// TestAccResourceAiProvider_ValidationExpectError pins the server
// precondition that attachments exist only on inference-mode resources: an
// attachment on an http-mode resource is rejected at apply time with the
// server's 400 "AI providers can only be attached to inference-mode
// resources", which the write routes (set, add, remove) all answer.
func TestAccResourceAiProvider_ValidationExpectError(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("Acceptance tests skipped unless env 'TF_ACC' set")
	}

	// The fixture identities embed a random token so parallel runs never
	// share them.
	rName := testRandToken()

	// The set/add/remove routers reject non-inference parents before they
	// look at the providers. The harness re-renders the apply failure and
	// wraps the long server JSON across lines, so each space in the phrase
	// becomes \s+ and the hyphen in "inference-mode" gets \s* after it:
	// the pattern matches wherever the wrap falls, while the whole
	// nine-word sequence still pins this server error against unrelated
	// 400s.
	inferenceModeError := regexp.MustCompile(`AI\s+providers\s+can\s+only\s+be\s+attached\s+to\s+inference-\s*mode\s+resources`)

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		// No attachment instance may survive the failed step.
		CheckDestroy: testAccCheckGoneAfterDestroy("pangolin_resource_ai_provider", testAccCheckResourceAiProviderGone),
		Steps: []resource.TestStep{
			{
				// Attaching to an http-mode resource must fail at apply time
				// with the server's inference-mode error.
				Config:      testAccResourceAiProviderConfigNonInference(rName),
				ExpectError: inferenceModeError,
			},
		},
	})
}

// testAccResourceAiProviderImportIdentifier builds the import identifier for
// the pair-keyed attachment: "<resource_id>/<provider_id>", the dialect
// documented in
// examples/resources/pangolin_resource_ai_provider/import-by-string-id.tf.
// Both halves live in the attachment's own state attributes from the create
// step, so the func supplies them rather than a hardcoded ImportStateId.
func testAccResourceAiProviderImportIdentifier(resourceName string) resource.ImportStateIdFunc {
	return func(s *terraform.State) (string, error) {
		for _, module := range s.Modules {
			for key, resourceState := range module.Resources {
				if key != resourceName || resourceState.Type != "pangolin_resource_ai_provider" {
					continue
				}

				if resourceState.Primary == nil {
					return "", fmt.Errorf("attachment %q has no state object to read its ids from", resourceName)
				}

				resourceID := resourceState.Primary.Attributes["resource_id"]
				if resourceID == "" {
					return "", fmt.Errorf("attachment %q has no resource_id in state; expected import identifier resource_id/provider_id", resourceName)
				}

				providerID := resourceState.Primary.Attributes["provider_id"]
				if providerID == "" {
					return "", fmt.Errorf("attachment %q has no provider_id in state; expected import identifier resource_id/provider_id", resourceName)
				}

				return fmt.Sprintf("%s/%s", resourceID, providerID), nil
			}
		}

		return "", fmt.Errorf("no pangolin_resource_ai_provider entry %q found in state", resourceName)
	}
}

// testAccDeleteResourceAiProviderOutOfBand issues the remove a non-Terraform
// actor would issue for the attachment held in state: the parent resource_id
// and the provider_id half of the composite pair. Removing the last attachment
// is allowed, so the detach answers 200 even though nothing remains.
func testAccDeleteResourceAiProviderOutOfBand(ctx context.Context, id string, attributes map[string]string) error {
	owner, err := strconv.ParseInt(attributes["resource_id"], 10, 64)
	if err != nil {
		return fmt.Errorf("attachment %q has a non-integer resource_id %q", id, attributes["resource_id"])
	}

	provider, err := strconv.ParseInt(attributes["provider_id"], 10, 64)
	if err != nil {
		return fmt.Errorf("attachment %q has a non-integer provider_id %q", id, attributes["provider_id"])
	}

	return client.NewClient(testURL, testToken).RemoveResourceAiProvider(ctx, owner, int(provider))
}

// testAccCheckResourceAiProviderGone asks the API for the attachment's parent
// resource's attachment list and returns nil only when the pair no longer
// appears in it, proving destroy actually detached it. After destroy the
// parent resource is gone too, so the list answering not-found proves the
// attachment went with it.
func testAccCheckResourceAiProviderGone(id string, attributes map[string]string) error {
	owner, err := strconv.ParseInt(attributes["resource_id"], 10, 64)
	if err != nil {
		return fmt.Errorf("attachment %q has a non-integer resource_id %q", id, attributes["resource_id"])
	}

	provider, err := strconv.ParseInt(attributes["provider_id"], 10, 64)
	if err != nil {
		return fmt.Errorf("attachment %q has a non-integer provider_id %q", id, attributes["provider_id"])
	}

	c := client.NewClient(testURL, testToken)
	providers, err := c.ListResourceAiProviders(context.Background(), owner)
	if err != nil {
		if client.IsNotFound(err) {
			return nil
		}
		return err
	}

	for _, item := range providers {
		if item.ProviderID == int(provider) {
			return fmt.Errorf("AI provider attachment %q still exists on the API", id)
		}
	}

	return nil
}

// testAccResourceAiProviderConfigBasic mirrors the minimal example in
// examples/resources/pangolin_resource_ai_provider/resource.tf: an inference
// resource, an openai provider, and a bare attachment. The known-type provider
// carries the canonical OpenAI endpoint like every ai_provider test fixture:
// the pinned server validates upstreamUrl before it applies the known-type
// defaults, so the fixture sets it explicitly.
func testAccResourceAiProviderConfigBasic(rName string) string {
	return fmt.Sprintf(`
provider "pangolin" {
	base_url = %[1]q
	token    = %[2]q
}

resource "pangolin_resource" "test" {
	org_id    = %[3]q
	name      = "test-ai-att-resource-%[4]s"
	mode      = "inference"
	subdomain = "test-ai-att-%[4]s"
	domain_id = "local"
	enabled   = true
}

resource "pangolin_ai_provider" "test" {
	org_id       = %[3]q
	name         = "AI Attachment Provider %[4]s"
	type         = "openai"
	api_key      = "sk-ai-att-%[4]s"
	upstream_url = "https://api.openai.com/v1"
	enabled      = true
}

resource "pangolin_resource_ai_provider" "test" {
	resource_id = pangolin_resource.test.id
	provider_id = pangolin_ai_provider.test.id
}
`, testURL, testToken, testOrgID, rName)
}

// testAccResourceAiProviderConfigSelect mirrors
// examples/resources/pangolin_resource_ai_provider/resource_select.tf: the
// attachment declares access_mode = "select" and nothing else. No model
// subset is configured — the model list itself lives under the resource's AI
// model API, outside this resource.
func testAccResourceAiProviderConfigSelect(rName string) string {
	return fmt.Sprintf(`
provider "pangolin" {
	base_url = %[1]q
	token    = %[2]q
}

resource "pangolin_resource" "test" {
	org_id    = %[3]q
	name      = "test-ai-sel-resource-%[4]s"
	mode      = "inference"
	subdomain = "test-ai-sel-%[4]s"
	domain_id = "local"
	enabled   = true
}

resource "pangolin_ai_provider" "test" {
	org_id       = %[3]q
	name         = "AI Attachment Select %[4]s"
	type         = "openai"
	api_key      = "sk-ai-sel-%[4]s"
	upstream_url = "https://api.openai.com/v1"
	enabled      = true
}

resource "pangolin_resource_ai_provider" "test" {
	resource_id = pangolin_resource.test.id
	provider_id = pangolin_ai_provider.test.id

	access_mode = "select"
}
`, testURL, testToken, testOrgID, rName)
}

// testAccResourceAiProviderConfigDisabled mirrors
// examples/resources/pangolin_resource_ai_provider/resource_disabled.tf: the
// attachment is stored disabled.
func testAccResourceAiProviderConfigDisabled(rName string) string {
	return fmt.Sprintf(`
provider "pangolin" {
	base_url = %[1]q
	token    = %[2]q
}

resource "pangolin_resource" "test" {
	org_id    = %[3]q
	name      = "test-ai-dis-resource-%[4]s"
	mode      = "inference"
	subdomain = "test-ai-dis-%[4]s"
	domain_id = "local"
	enabled   = true
}

resource "pangolin_ai_provider" "test" {
	org_id       = %[3]q
	name         = "AI Attachment Disabled %[4]s"
	type         = "openai"
	api_key      = "sk-ai-dis-%[4]s"
	upstream_url = "https://api.openai.com/v1"
	enabled      = true
}

resource "pangolin_resource_ai_provider" "test" {
	resource_id = pangolin_resource.test.id
	provider_id = pangolin_ai_provider.test.id

	enabled = false
}
`, testURL, testToken, testOrgID, rName)
}

// testAccResourceAiProviderConfigDisabledUpdated flips the disabled
// attachment's enabled flag back to true; nothing else changes.
func testAccResourceAiProviderConfigDisabledUpdated(rName string) string {
	return fmt.Sprintf(`
provider "pangolin" {
	base_url = %[1]q
	token    = %[2]q
}

resource "pangolin_resource" "test" {
	org_id    = %[3]q
	name      = "test-ai-dis-resource-%[4]s"
	mode      = "inference"
	subdomain = "test-ai-dis-%[4]s"
	domain_id = "local"
	enabled   = true
}

resource "pangolin_ai_provider" "test" {
	org_id       = %[3]q
	name         = "AI Attachment Disabled %[4]s"
	type         = "openai"
	api_key      = "sk-ai-dis-%[4]s"
	upstream_url = "https://api.openai.com/v1"
	enabled      = true
}

resource "pangolin_resource_ai_provider" "test" {
	resource_id = pangolin_resource.test.id
	provider_id = pangolin_ai_provider.test.id

	enabled = true
}
`, testURL, testToken, testOrgID, rName)
}

// testAccResourceAiProviderConfigMultiple mirrors
// examples/resources/pangolin_resource_ai_provider/resource_multiple.tf: two
// providers attached to one inference resource. Both configs name the
// attachment instances primary/secondary so the flip step can address the
// secondary alone. The set endpoint replaces the whole attachment list, so
// the two read-modify-write creates must not interleave: depends_on
// serializes the secondary attach behind the primary.
func testAccResourceAiProviderConfigMultiple(rName string) string {
	return fmt.Sprintf(`
provider "pangolin" {
	base_url = %[1]q
	token    = %[2]q
}

resource "pangolin_resource" "test" {
	org_id    = %[3]q
	name      = "test-ai-multi-resource-%[4]s"
	mode      = "inference"
	subdomain = "test-ai-multi-%[4]s"
	domain_id = "local"
	enabled   = true
}

resource "pangolin_ai_provider" "primary" {
	org_id       = %[3]q
	name         = "AI Attachment Primary %[4]s"
	type         = "openai"
	api_key      = "sk-ai-att-p-%[4]s"
	upstream_url = "https://api.openai.com/v1"
	enabled      = true
}

resource "pangolin_ai_provider" "secondary" {
	org_id       = %[3]q
	name         = "AI Attachment Secondary %[4]s"
	type         = "anthropic"
	api_key      = "sk-ai-att-s-%[4]s"
	upstream_url = "https://api.anthropic.com"
	enabled      = true
}

resource "pangolin_resource_ai_provider" "primary" {
	resource_id = pangolin_resource.test.id
	provider_id = pangolin_ai_provider.primary.id
}

resource "pangolin_resource_ai_provider" "secondary" {
	resource_id = pangolin_resource.test.id
	provider_id = pangolin_ai_provider.secondary.id

	depends_on = [pangolin_resource_ai_provider.primary]
}
`, testURL, testToken, testOrgID, rName)
}

// testAccResourceAiProviderConfigMultipleUpdated flips the secondary
// attachment's enabled flag to false; the primary attachment and both parents
// stay byte-identical, so the plan must touch the secondary alone.
func testAccResourceAiProviderConfigMultipleUpdated(rName string) string {
	return fmt.Sprintf(`
provider "pangolin" {
	base_url = %[1]q
	token    = %[2]q
}

resource "pangolin_resource" "test" {
	org_id    = %[3]q
	name      = "test-ai-multi-resource-%[4]s"
	mode      = "inference"
	subdomain = "test-ai-multi-%[4]s"
	domain_id = "local"
	enabled   = true
}

resource "pangolin_ai_provider" "primary" {
	org_id       = %[3]q
	name         = "AI Attachment Primary %[4]s"
	type         = "openai"
	api_key      = "sk-ai-att-p-%[4]s"
	upstream_url = "https://api.openai.com/v1"
	enabled      = true
}

resource "pangolin_ai_provider" "secondary" {
	org_id       = %[3]q
	name         = "AI Attachment Secondary %[4]s"
	type         = "anthropic"
	api_key      = "sk-ai-att-s-%[4]s"
	upstream_url = "https://api.anthropic.com"
	enabled      = true
}

resource "pangolin_resource_ai_provider" "primary" {
	resource_id = pangolin_resource.test.id
	provider_id = pangolin_ai_provider.primary.id
}

resource "pangolin_resource_ai_provider" "secondary" {
	resource_id = pangolin_resource.test.id
	provider_id = pangolin_ai_provider.secondary.id

	enabled = false

	depends_on = [pangolin_resource_ai_provider.primary]
}
`, testURL, testToken, testOrgID, rName)
}

// testAccResourceAiProviderConfigUpdated flips both mutable attributes in
// place: the access mode moves from inherit to select and the attachment
// disables. The parent fixture is byte-identical to the basic one — only the
// attachment block differs — so the pair stays put and the plan must be an
// update, not a replacement.
func testAccResourceAiProviderConfigUpdated(rName string) string {
	return fmt.Sprintf(`
provider "pangolin" {
	base_url = %[1]q
	token    = %[2]q
}

resource "pangolin_resource" "test" {
	org_id    = %[3]q
	name      = "test-ai-att-resource-%[4]s"
	mode      = "inference"
	subdomain = "test-ai-att-%[4]s"
	domain_id = "local"
	enabled   = true
}

resource "pangolin_ai_provider" "test" {
	org_id       = %[3]q
	name         = "AI Attachment Provider %[4]s"
	type         = "openai"
	api_key      = "sk-ai-att-%[4]s"
	upstream_url = "https://api.openai.com/v1"
	enabled      = true
}

resource "pangolin_resource_ai_provider" "test" {
	resource_id = pangolin_resource.test.id
	provider_id = pangolin_ai_provider.test.id

	access_mode = "select"
	enabled     = false
}
`, testURL, testToken, testOrgID, rName)
}

// testAccResourceAiProviderConfigNonInference pairs a valid openai provider
// with an http-mode resource: the attachment must be rejected at apply time
// because attachments exist only on inference-mode resources.
func testAccResourceAiProviderConfigNonInference(rName string) string {
	return fmt.Sprintf(`
provider "pangolin" {
	base_url = %[1]q
	token    = %[2]q
}

resource "pangolin_resource" "test" {
	org_id    = %[3]q
	name      = "test-ai-val-http-%[4]s"
	mode      = "http"
	subdomain = "test-ai-val-%[4]s"
	domain_id = "local"
	enabled   = true
}

resource "pangolin_ai_provider" "test" {
	org_id       = %[3]q
	name         = "AI Attachment Validation %[4]s"
	type         = "openai"
	api_key      = "sk-ai-val-%[4]s"
	upstream_url = "https://api.openai.com/v1"
	enabled      = true
}

resource "pangolin_resource_ai_provider" "test" {
	resource_id = pangolin_resource.test.id
	provider_id = pangolin_ai_provider.test.id
}
`, testURL, testToken, testOrgID, rName)
}
