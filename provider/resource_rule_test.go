package provider

import (
	"fmt"
	"os"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/compare"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
)

func TestAccRule_Basic(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("Acceptance tests skipped unless env 'TF_ACC' set")
	}

	// rName randomizes the parent fixture identity so parallel runs never
	// share it.
	rName := testRandToken()

	// ruleID pins the id the API assigns at create time across every step.
	// The docs now tell users to address a rule as resource_id/rule_id
	// (docs/resources/rule.md "## Import", from
	// examples/resources/pangolin_rule/import.sh), so an id that silently
	// changes across update would break import for real users even though the
	// plan looks clean.
	ruleID := statecheck.CompareValue(compare.ValuesSame())

	// Create and Read testing
	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckGoneAfterDestroy("pangolin_rule", testAccCheckRuleGone),
		Steps: []resource.TestStep{
			{
				// Create and Read testing
				Config: testAccRuleConfigBasic(rName),
				ConfigStateChecks: []statecheck.StateCheck{
					ruleID.AddStateValue("pangolin_rule.test", tfjsonpath.New("id")),
					statecheck.ExpectKnownValue("pangolin_rule.test", tfjsonpath.New("action"), knownvalue.StringExact("DROP")),
					statecheck.ExpectKnownValue("pangolin_rule.test", tfjsonpath.New("match"), knownvalue.StringExact("CIDR")),
					statecheck.ExpectKnownValue("pangolin_rule.test", tfjsonpath.New("value"), knownvalue.StringExact("100.0.0.0/24")),
					statecheck.ExpectKnownValue("pangolin_rule.test", tfjsonpath.New("priority"), knownvalue.Int32Exact(1)),
					statecheck.ExpectKnownValue("pangolin_rule.test", tfjsonpath.New("enabled"), knownvalue.Bool(true)),
					statecheck.ExpectKnownValue("pangolin_rule.test", tfjsonpath.New("resource_id"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue("pangolin_rule.test", tfjsonpath.New("id"), knownvalue.NotNull()),
				},
			},
			{
				// Update and Read testing
				Config: testAccRuleConfigUpdated(rName),
				ConfigStateChecks: []statecheck.StateCheck{
					ruleID.AddStateValue("pangolin_rule.test", tfjsonpath.New("id")),
					statecheck.ExpectKnownValue("pangolin_rule.test", tfjsonpath.New("priority"), knownvalue.Int32Exact(0)),
					statecheck.ExpectKnownValue("pangolin_rule.test", tfjsonpath.New("enabled"), knownvalue.Bool(false)),
					statecheck.ExpectKnownValue("pangolin_rule.test", tfjsonpath.New("action"), knownvalue.StringExact("ACCEPT")),
					// match and value stay put across the update; together with the
					// unchanged id (the ruleID CompareValue above) a silent
					// destroy+recreate can no longer pass this test.
					statecheck.ExpectKnownValue("pangolin_rule.test", tfjsonpath.New("match"), knownvalue.StringExact("CIDR")),
					statecheck.ExpectKnownValue("pangolin_rule.test", tfjsonpath.New("value"), knownvalue.StringExact("100.0.0.0/24")),
				},
			},
			{
				// Import testing: the identifier shape is <resource_id>/<rule_id>, the
				// dialect documented in examples/resources/pangolin_rule/import.sh
				// (`terraform import pangolin_rule.example "22/1"`). The ids are only
				// known at runtime, so ImportStateIdFunc supplies them rather than
				// ImportStateId.
				ResourceName:      "pangolin_rule.test",
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateIdFunc: testAccRuleImportIdentifier("pangolin_rule.test"),
			},
		},
	})
}

func TestAccRule_Region(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("Acceptance tests skipped unless env 'TF_ACC' set")
	}

	// One step proving the widened match enum: REGION is accepted and the
	// upstream validator only rejects values it cannot parse as a region.
	// rName randomizes the parent fixture identity so parallel runs never
	// share it.
	rName := testRandToken()

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckGoneAfterDestroy("pangolin_rule", testAccCheckRuleGone),
		Steps: []resource.TestStep{
			{
				// Create and Read testing
				Config: testAccRuleConfigRegion(rName),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("pangolin_rule.test", tfjsonpath.New("action"), knownvalue.StringExact("DROP")),
					statecheck.ExpectKnownValue("pangolin_rule.test", tfjsonpath.New("match"), knownvalue.StringExact("REGION")),
					statecheck.ExpectKnownValue("pangolin_rule.test", tfjsonpath.New("value"), knownvalue.StringExact("021")),
					statecheck.ExpectKnownValue("pangolin_rule.test", tfjsonpath.New("priority"), knownvalue.Int32Exact(2)),
					statecheck.ExpectKnownValue("pangolin_rule.test", tfjsonpath.New("id"), knownvalue.NotNull()),
				},
			},
		},
	})
}

// testAccRuleImportIdentifier builds the import identifier for the new
// resource_id/rule_id dialect: "<parent resource id>/<rule id>", the shape
// documented in examples/resources/pangolin_rule/import.sh
// (`terraform import pangolin_rule.example "22/1"`). Both ids only exist at
// runtime, so the func wins over ImportStateId on TestStep.
func testAccRuleImportIdentifier(resourceName string) resource.ImportStateIdFunc {
	return func(s *terraform.State) (string, error) {
		for _, module := range s.Modules {
			for key, resourceState := range module.Resources {
				if key != resourceName || resourceState.Type != "pangolin_rule" {
					continue
				}

				if resourceState.Primary == nil {
					return "", fmt.Errorf("rule %q has no state object to read its ids from", resourceName)
				}

				resourceID := resourceState.Primary.Attributes["resource_id"]
				if resourceID == "" {
					return "", fmt.Errorf("rule %q has no resource_id in state; expected import identifier resource_id/rule_id", resourceName)
				}

				return fmt.Sprintf("%s/%s", resourceID, resourceState.Primary.ID), nil
			}
		}

		return "", fmt.Errorf("no pangolin_rule entry %q found in state", resourceName)
	}
}

func testAccRuleConfigBasic(rName string) string {
	return fmt.Sprintf(`
provider "pangolin" {
    base_url = %[1]q
    token    = %[2]q
}

resource "pangolin_resource" "test" {
    org_id      = %[3]q
    name        = "test-rules-app-%[4]s"
    mode        = "http"
    subdomain   = "test-rules-%[4]s"
    domain_id   = "local"
    apply_rules = true
}

resource "pangolin_rule" "test" {
    resource_id = pangolin_resource.test.id
    action      = "DROP"
    match       = "CIDR"
    value       = "100.0.0.0/24"
    priority    = 1
}
`, testURL, testToken, testOrgID, rName)
}

func testAccRuleConfigUpdated(rName string) string {
	return fmt.Sprintf(`
provider "pangolin" {
    base_url = %[1]q
    token    = %[2]q
}

resource "pangolin_resource" "test" {
    org_id      = %[3]q
    name        = "test-rules-app-%[4]s"
    mode        = "http"
    subdomain   = "test-rules-%[4]s"
    domain_id   = "local"
    apply_rules = true
}

resource "pangolin_rule" "test" {
    resource_id = pangolin_resource.test.id
    action      = "ACCEPT"
    match       = "CIDR"
    value       = "100.0.0.0/24"
    priority    = 0
    enabled     = false
}
`, testURL, testToken, testOrgID, rName)
}

func testAccRuleConfigRegion(rName string) string {
	return fmt.Sprintf(`
provider "pangolin" {
    base_url = %[1]q
    token    = %[2]q
}

resource "pangolin_resource" "test" {
    org_id      = %[3]q
    name        = "test-rules-region-app-%[4]s"
    mode        = "http"
    subdomain   = "test-rules-region-%[4]s"
    domain_id   = "local"
    apply_rules = true
}

resource "pangolin_rule" "test" {
    resource_id = pangolin_resource.test.id
    action      = "DROP"
    match       = "REGION"
    value       = "021"
    priority    = 2
}
`, testURL, testToken, testOrgID, rName)
}
