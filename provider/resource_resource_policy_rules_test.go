package provider

import (
	"fmt"
	"os"
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
)

// The pangolin_resource_policy_rules tests mirror the signed-off examples in
// examples/resources/pangolin_resource_policy_rules/. The resource manages the
// inline access policy of a parent pangolin_resource as one list attribute:
// every write POSTs {applyRules, rules[]} to /resource-policy/{id}/rules and
// replaces the server's whole rule set. Two facts shape the assertions:
//
//   - Policy ids are server-recycled rowids (plain SQLite rowid, no
//     AUTOINCREMENT): the numeric resource_policy_id must never be pinned
//     across a delete/recreate, only its presence; the policy niceId is the
//     stable unique anchor.
//   - Rule ids are ephemeral: the set endpoint deletes any existing rule whose
//     ruleId is absent from the body and mints new ids, so assertions pin
//     action/match/value/priority/enabled, never ruleId.
//
// The instance's id attribute is the parent resource id, which is also the
// import key.

func TestAccResourcePolicyRules_Basic(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("Acceptance tests skipped unless env 'TF_ACC' set")
	}

	// rName randomizes the parent fixture identity so parallel runs never
	// share it.
	rName := testRandToken()

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckGoneAfterDestroy("pangolin_resource_policy_rules", testAccCheckResourcePolicyRulesGone),
		Steps: []resource.TestStep{
			{
				// Create and Read testing: mirrors
				// examples/resources/pangolin_resource_policy_rules/resource.tf
				// — an inference parent carrying one DROP/COUNTRY policy rule.
				Config: testAccResourcePolicyRulesConfigBasic(rName),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("pangolin_resource_policy_rules.test", tfjsonpath.New("apply_rules"), knownvalue.Bool(true)),
					statecheck.ExpectKnownValue("pangolin_resource_policy_rules.test", tfjsonpath.New("rules"), knownvalue.ListSizeExact(1)),
					// Membership is order independent: the set endpoint treats
					// the list as a set, and the server's rule ids never reach
					// state, so only the entry contents are pinned.
					statecheck.ExpectKnownValue("pangolin_resource_policy_rules.test", tfjsonpath.New("rules"), listContains(knownvalue.ObjectPartial(map[string]knownvalue.Check{
						"action":   knownvalue.StringExact("DROP"),
						"match":    knownvalue.StringExact("COUNTRY"),
						"value":    knownvalue.StringExact("CN"),
						"priority": knownvalue.Int32Exact(1),
						"enabled":  knownvalue.Bool(true),
					}))),
					// The id is the parent resource id; the import step below
					// proves the round-trip through it.
					statecheck.ExpectKnownValue("pangolin_resource_policy_rules.test", tfjsonpath.New("id"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue("pangolin_resource_policy_rules.test", tfjsonpath.New("resource_id"), knownvalue.NotNull()),
					// The numeric policy id is recomputed on every read because
					// the server recycles policy ids, so only presence is
					// pinned; the niceId is the stable unique anchor.
					statecheck.ExpectKnownValue("pangolin_resource_policy_rules.test", tfjsonpath.New("resource_policy_id"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue("pangolin_resource_policy_rules.test", tfjsonpath.New("resource_policy_nice_id"), knownvalue.NotNull()),
				},
			},
			{
				// Import testing: the import key is the parent resource's id,
				// the dialect documented in
				// examples/resources/pangolin_resource_policy_rules/import.sh
				// (`terraform import pangolin_resource_policy_rules.ai_gateway
				// 22`). The numeric policy id is recomputed on every read, but
				// the same live policy backs both reads, so
				// ImportStateVerify holds.
				ResourceName:      "pangolin_resource_policy_rules.test",
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateIdFunc: testAccResourcePolicyRulesImportIdentifier("pangolin_resource_policy_rules.test"),
			},
		},
	})
}

func TestAccResourcePolicyRules_RuleSetUpdate(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("Acceptance tests skipped unless env 'TF_ACC' set")
	}

	// rName randomizes the parent fixture identity so parallel runs never
	// share it.
	rName := testRandToken()

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckGoneAfterDestroy("pangolin_resource_policy_rules", testAccCheckResourcePolicyRulesGone),
		Steps: []resource.TestStep{
			{
				// Create and Read testing: the ordered rule set from
				// examples/resources/pangolin_resource_policy_rules/resource_rule_set.tf
				// — an explicit ACCEPT above a geo DROP, with a disabled
				// PASS-to-auth entry.
				Config: testAccResourcePolicyRulesConfigRuleSet(rName),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("pangolin_resource_policy_rules.test", tfjsonpath.New("apply_rules"), knownvalue.Bool(true)),
					statecheck.ExpectKnownValue("pangolin_resource_policy_rules.test", tfjsonpath.New("rules"), knownvalue.ListSizeExact(3)),
					statecheck.ExpectKnownValue("pangolin_resource_policy_rules.test", tfjsonpath.New("rules"), listContains(
						knownvalue.ObjectPartial(map[string]knownvalue.Check{
							"action":   knownvalue.StringExact("ACCEPT"),
							"match":    knownvalue.StringExact("CIDR"),
							"value":    knownvalue.StringExact("100.64.0.0/16"),
							"priority": knownvalue.Int32Exact(1),
							"enabled":  knownvalue.Bool(true),
						}),
						knownvalue.ObjectPartial(map[string]knownvalue.Check{
							"action":   knownvalue.StringExact("DROP"),
							"match":    knownvalue.StringExact("COUNTRY"),
							"value":    knownvalue.StringExact("CN"),
							"priority": knownvalue.Int32Exact(2),
							"enabled":  knownvalue.Bool(true),
						}),
						knownvalue.ObjectPartial(map[string]knownvalue.Check{
							"action":   knownvalue.StringExact("PASS"),
							"match":    knownvalue.StringExact("PATH"),
							"value":    knownvalue.StringExact("/v1/models"),
							"priority": knownvalue.Int32Exact(3),
							"enabled":  knownvalue.Bool(false),
						}),
					)),
					statecheck.ExpectKnownValue("pangolin_resource_policy_rules.test", tfjsonpath.New("id"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue("pangolin_resource_policy_rules.test", tfjsonpath.New("resource_policy_id"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue("pangolin_resource_policy_rules.test", tfjsonpath.New("resource_policy_nice_id"), knownvalue.NotNull()),
				},
			},
			{
				// Update and Read testing: the whole list replaces the
				// server's rule set. The ACCEPT CIDR entry changes priority,
				// the disabled PASS entry flips enabled, the DROP COUNTRY
				// entry is removed, an ACCEPT IP entry is added, and
				// apply_rules toggles to false. ListSizeExact(3) plus the
				// three memberships below prove the replaced set: a surviving
				// DROP COUNTRY entry would make the size 4. Rule ids are
				// ephemeral, so none is asserted.
				Config: testAccResourcePolicyRulesConfigRuleSetUpdated(rName),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("pangolin_resource_policy_rules.test", tfjsonpath.New("apply_rules"), knownvalue.Bool(false)),
					statecheck.ExpectKnownValue("pangolin_resource_policy_rules.test", tfjsonpath.New("rules"), knownvalue.ListSizeExact(3)),
					statecheck.ExpectKnownValue("pangolin_resource_policy_rules.test", tfjsonpath.New("rules"), listContains(
						knownvalue.ObjectPartial(map[string]knownvalue.Check{
							"action":   knownvalue.StringExact("ACCEPT"),
							"match":    knownvalue.StringExact("CIDR"),
							"value":    knownvalue.StringExact("100.64.0.0/16"),
							"priority": knownvalue.Int32Exact(5),
							"enabled":  knownvalue.Bool(true),
						}),
						knownvalue.ObjectPartial(map[string]knownvalue.Check{
							"action":   knownvalue.StringExact("PASS"),
							"match":    knownvalue.StringExact("PATH"),
							"value":    knownvalue.StringExact("/v1/models"),
							"priority": knownvalue.Int32Exact(3),
							"enabled":  knownvalue.Bool(true),
						}),
						knownvalue.ObjectPartial(map[string]knownvalue.Check{
							"action":   knownvalue.StringExact("ACCEPT"),
							"match":    knownvalue.StringExact("IP"),
							"value":    knownvalue.StringExact("203.0.113.10"),
							"priority": knownvalue.Int32Exact(1),
							"enabled":  knownvalue.Bool(true),
						}),
					)),
				},
			},
		},
	})
}

// testAccResourcePolicyRulesChecks asserts the single-rule fixture's
// attributes. The out-of-band delete is added only by the step that expects
// a non-empty plan afterwards. The numeric policy id is pinned by presence
// only: the recreate below lands on a fresh inline policy whose rowid the
// server may have recycled.
func testAccResourcePolicyRulesChecks() []statecheck.StateCheck {
	return []statecheck.StateCheck{
		statecheck.ExpectKnownValue("pangolin_resource_policy_rules.test", tfjsonpath.New("apply_rules"), knownvalue.Bool(true)),
		statecheck.ExpectKnownValue("pangolin_resource_policy_rules.test", tfjsonpath.New("rules"), knownvalue.ListSizeExact(1)),
		statecheck.ExpectKnownValue("pangolin_resource_policy_rules.test", tfjsonpath.New("rules"), listContains(knownvalue.ObjectPartial(map[string]knownvalue.Check{
			"action":   knownvalue.StringExact("DROP"),
			"match":    knownvalue.StringExact("COUNTRY"),
			"value":    knownvalue.StringExact("CN"),
			"priority": knownvalue.Int32Exact(1),
			"enabled":  knownvalue.Bool(true),
		}))),
		statecheck.ExpectKnownValue("pangolin_resource_policy_rules.test", tfjsonpath.New("resource_id"), knownvalue.NotNull()),
		statecheck.ExpectKnownValue("pangolin_resource_policy_rules.test", tfjsonpath.New("resource_policy_id"), knownvalue.NotNull()),
		statecheck.ExpectKnownValue("pangolin_resource_policy_rules.test", tfjsonpath.New("resource_policy_nice_id"), knownvalue.NotNull()),
	}
}

// TestAccResourcePolicyRules_Disappears proves the Read path's parent
// resolution: deleting the parent resource out-of-band deletes its inline
// policy with it, and the policy rules resource must remove itself from state
// when the parent lookup answers 404, so the next plan proposes recreation
// instead of erroring.
func TestAccResourcePolicyRules_Disappears(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("Acceptance tests skipped unless env 'TF_ACC' set")
	}

	// rName randomizes the parent fixture identity so parallel runs never
	// share it.
	rName := testRandToken()

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				// Create and Read testing. The out-of-band delete actor is the
				// shared resource delete helper: the instance's id attribute
				// is exactly the parent resource id, and deleting the parent
				// takes the inline policy with it. Both resources' next Read
				// answers 404, so this step's final plan is non-empty: the
				// parent and the policy rules must be recreated.
				// Disappears scenario:
				// https://developer.hashicorp.com/terraform/plugin/testing/testing-patterns#disappears-scenario
				Config: testAccResourcePolicyRulesConfigDisappears(rName),
				ConfigStateChecks: append(testAccResourcePolicyRulesChecks(),
					testAccDeleteOutOfBandStateCheck("pangolin_resource_policy_rules", "pangolin_resource_policy_rules.test", testAccDeleteResourceOutOfBand),
				),
				ExpectNonEmptyPlan: true,
			},
			{
				// Recreate the parent and the policy rules the out-of-band
				// delete removed. The fresh inline policy may carry a
				// recycled numeric policy id, so the shared checks pin
				// presence, never the number.
				Config:            testAccResourcePolicyRulesConfigDisappears(rName),
				ConfigStateChecks: testAccResourcePolicyRulesChecks(),
			},
		},
		// Destroy testing: the policy rules instance must be verifiably
		// absent from the API afterwards.
		CheckDestroy: testAccCheckGoneAfterDestroy("pangolin_resource_policy_rules", testAccCheckResourcePolicyRulesGone),
	})
}

// TestAccResourcePolicyRules_ModeGuard pins the raw-mode guard: the server
// accepts policy rules on tcp/udp parents but nothing enforces them for
// raw-mode traffic, so the resource must reject tcp/udp parents with its own
// diagnostic before the API call. The guard's diagnostic must mirror the
// checkConflicts style in provider/resource_resource.go ("`mode` must not be
// `tcp` or `udp` to set `roles`"); the recommended wording is:
//
//	the parent resource's `mode` must not be `tcp` or `udp`;
//	`pangolin_resource_policy_rules` is not enforced for raw-mode traffic
//
// The regexp requires the word "mode" followed by tcp/udp/raw. The server
// ACCEPTS the write on a tcp parent, so a missing guard makes this step apply
// cleanly and fail the ExpectError match instead of hiding behind an API
// error.
func TestAccResourcePolicyRules_ModeGuard(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("Acceptance tests skipped unless env 'TF_ACC' set")
	}

	// rName randomizes the parent fixture identity so parallel runs never
	// share it.
	rName := testRandToken()

	wantError := regexp.MustCompile("(?i)mode.{0,200}(tcp|udp|raw)")

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		// No policy rules instance may survive the failed step.
		CheckDestroy: testAccCheckGoneAfterDestroy("pangolin_resource_policy_rules", testAccCheckResourcePolicyRulesGone),
		Steps: []resource.TestStep{
			{
				// A tcp-mode parent (proxy_port, no domain) carrying a policy
				// rule set must fail at apply time with wantError.
				Config:      testAccResourcePolicyRulesConfigTCPModeGuard(rName),
				ExpectError: wantError,
			},
		},
	})
}

// TestAccResourcePolicyRules_ValidationExpectError pins the plan-time schema
// validators on the rules entries, mirroring the pangolin_rule constraints
// (OneOf on action, AtLeast(0) on priority): a negative priority and an
// out-of-enum action must be rejected at plan time, before any API call. The
// regexps match the framework validator messages: the AtLeast detail renders
// as "Attribute rules[0].priority value must be at least 0, got: -1", and
// the OneOf description is "value must be one of: ...".
func TestAccResourcePolicyRules_ValidationExpectError(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("Acceptance tests skipped unless env 'TF_ACC' set")
	}

	// rName randomizes the parent fixture identity so parallel runs never
	// share it.
	rName := testRandToken()

	priorityError := regexp.MustCompile("(?i)priority.{0,60}at least 0")
	actionError := regexp.MustCompile("(?i)value must be one of")

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		// No instance may survive either failed step.
		CheckDestroy: testAccCheckGoneAfterDestroy("pangolin_resource_policy_rules", testAccCheckResourcePolicyRulesGone),
		Steps: []resource.TestStep{
			{
				// priority = -1 must fail at plan time.
				Config:      testAccResourcePolicyRulesConfigInvalidPriority(rName),
				ExpectError: priorityError,
			},
			{
				// action = "BLOCK" is outside ACCEPT/DROP/PASS and must fail
				// at plan time.
				Config:      testAccResourcePolicyRulesConfigInvalidAction(rName),
				ExpectError: actionError,
			},
		},
	})
}

// testAccResourcePolicyRulesImportIdentifier builds the import identifier for
// the policy rules resource: the parent resource's id, which is exactly the
// instance's own id attribute — the dialect documented in
// examples/resources/pangolin_resource_policy_rules/import.sh.
func testAccResourcePolicyRulesImportIdentifier(resourceName string) resource.ImportStateIdFunc {
	return func(s *terraform.State) (string, error) {
		for _, module := range s.Modules {
			for key, resourceState := range module.Resources {
				if key != resourceName || resourceState.Type != "pangolin_resource_policy_rules" {
					continue
				}

				if resourceState.Primary == nil {
					return "", fmt.Errorf("policy rules %q has no state object to read its id from", resourceName)
				}

				return resourceState.Primary.ID, nil
			}
		}

		return "", fmt.Errorf("no pangolin_resource_policy_rules entry %q found in state", resourceName)
	}
}

// testAccCheckResourcePolicyRulesGone asks the API for the instance's parent
// resource — the instance's id is the parent resource id, and the inline
// policy is deleted together with its parent — and returns nil only when the
// lookup answers not-found, proving destroy actually removed the policy rules.
func testAccCheckResourcePolicyRulesGone(id string, attributes map[string]string) error {
	return testAccCheckResourceGone(id, attributes)
}

func testAccResourcePolicyRulesConfigBasic(rName string) string {
	return fmt.Sprintf(`
provider "pangolin" {
    base_url = %[1]q
    token    = %[2]q
}

resource "pangolin_resource" "test" {
    org_id    = %[3]q
    name      = "test-policy-rules-app-%[4]s"
    mode      = "inference"
    subdomain = "test-policy-rules-%[4]s"
    domain_id = "local"
}

resource "pangolin_resource_policy_rules" "test" {
    resource_id = pangolin_resource.test.id
    apply_rules = true

    rules = [
        {
            action   = "DROP"
            match    = "COUNTRY"
            value    = "CN"
            priority = 1
        },
    ]
}
`, testURL, testToken, testOrgID, rName)
}

func testAccResourcePolicyRulesConfigRuleSet(rName string) string {
	return fmt.Sprintf(`
provider "pangolin" {
    base_url = %[1]q
    token    = %[2]q
}

resource "pangolin_resource" "test" {
    org_id    = %[3]q
    name      = "test-policy-rules-set-app-%[4]s"
    mode      = "inference"
    subdomain = "test-policy-rules-set-%[4]s"
    domain_id = "local"
}

resource "pangolin_resource_policy_rules" "test" {
    resource_id = pangolin_resource.test.id
    apply_rules = true

    rules = [
        {
            action   = "ACCEPT"
            match    = "CIDR"
            value    = "100.64.0.0/16"
            priority = 1
        },
        {
            action   = "DROP"
            match    = "COUNTRY"
            value    = "CN"
            priority = 2
        },
        {
            action   = "PASS"
            match    = "PATH"
            value    = "/v1/models"
            priority = 3
            enabled  = false
        },
    ]
}
`, testURL, testToken, testOrgID, rName)
}

func testAccResourcePolicyRulesConfigRuleSetUpdated(rName string) string {
	return fmt.Sprintf(`
provider "pangolin" {
    base_url = %[1]q
    token    = %[2]q
}

resource "pangolin_resource" "test" {
    org_id    = %[3]q
    name      = "test-policy-rules-set-app-%[4]s"
    mode      = "inference"
    subdomain = "test-policy-rules-set-%[4]s"
    domain_id = "local"
}

resource "pangolin_resource_policy_rules" "test" {
    resource_id = pangolin_resource.test.id
    apply_rules = false

    rules = [
        {
            action   = "ACCEPT"
            match    = "CIDR"
            value    = "100.64.0.0/16"
            priority = 5
        },
        {
            action   = "PASS"
            match    = "PATH"
            value    = "/v1/models"
            priority = 3
            enabled  = true
        },
        {
            action   = "ACCEPT"
            match    = "IP"
            value    = "203.0.113.10"
            priority = 1
        },
    ]
}
`, testURL, testToken, testOrgID, rName)
}

func testAccResourcePolicyRulesConfigDisappears(rName string) string {
	return fmt.Sprintf(`
provider "pangolin" {
    base_url = %[1]q
    token    = %[2]q
}

resource "pangolin_resource" "test" {
    org_id    = %[3]q
    name      = "test-policy-rules-gone-app-%[4]s"
    mode      = "inference"
    subdomain = "test-policy-rules-gone-%[4]s"
    domain_id = "local"
}

resource "pangolin_resource_policy_rules" "test" {
    resource_id = pangolin_resource.test.id
    apply_rules = true

    rules = [
        {
            action   = "DROP"
            match    = "COUNTRY"
            value    = "CN"
            priority = 1
        },
    ]
}
`, testURL, testToken, testOrgID, rName)
}

// testAccResourcePolicyRulesConfigTCPModeGuard is the raw-mode guard fixture:
// a tcp-mode parent (proxy_port, no domain — TCP mode carries neither) with a
// policy rule set the resource must refuse.
func testAccResourcePolicyRulesConfigTCPModeGuard(rName string) string {
	return fmt.Sprintf(`
provider "pangolin" {
    base_url = %[1]q
    token    = %[2]q
}

resource "pangolin_resource" "test" {
    org_id     = %[3]q
    name       = "test-policy-rules-tcp-app-%[4]s"
    mode       = "tcp"
    proxy_port = 8080
    enabled    = true
}

resource "pangolin_resource_policy_rules" "test" {
    resource_id = pangolin_resource.test.id
    apply_rules = true

    rules = [
        {
            action   = "DROP"
            match    = "CIDR"
            value    = "100.0.0.0/24"
            priority = 1
        },
    ]
}
`, testURL, testToken, testOrgID, rName)
}

// testAccResourcePolicyRulesConfigInvalidPriority carries priority = -1,
// below the schema's AtLeast(0) floor mirrored from pangolin_rule. The plan
// must fail before any API call.
func testAccResourcePolicyRulesConfigInvalidPriority(rName string) string {
	return fmt.Sprintf(`
provider "pangolin" {
    base_url = %[1]q
    token    = %[2]q
}

resource "pangolin_resource" "test" {
    org_id    = %[3]q
    name      = "test-policy-rules-validation-app-%[4]s"
    mode      = "inference"
    subdomain = "test-policy-rules-validation-%[4]s"
    domain_id = "local"
}

resource "pangolin_resource_policy_rules" "test" {
    resource_id = pangolin_resource.test.id
    apply_rules = true

    rules = [
        {
            action   = "DROP"
            match    = "CIDR"
            value    = "100.0.0.0/24"
            priority = -1
        },
    ]
}
`, testURL, testToken, testOrgID, rName)
}

// testAccResourcePolicyRulesConfigInvalidAction carries action = "BLOCK",
// outside the ACCEPT/DROP/PASS enum mirrored from pangolin_rule. The plan
// must fail before any API call.
func testAccResourcePolicyRulesConfigInvalidAction(rName string) string {
	return fmt.Sprintf(`
provider "pangolin" {
    base_url = %[1]q
    token    = %[2]q
}

resource "pangolin_resource" "test" {
    org_id    = %[3]q
    name      = "test-policy-rules-validation-app-%[4]s"
    mode      = "inference"
    subdomain = "test-policy-rules-validation-%[4]s"
    domain_id = "local"
}

resource "pangolin_resource_policy_rules" "test" {
    resource_id = pangolin_resource.test.id
    apply_rules = true

    rules = [
        {
            action   = "BLOCK"
            match    = "CIDR"
            value    = "100.0.0.0/24"
            priority = 1
        },
    ]
}
`, testURL, testToken, testOrgID, rName)
}
