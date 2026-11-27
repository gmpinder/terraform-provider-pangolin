package provider

import (
	"fmt"
	"os"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func TestAccRule_Basic(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("Acceptance tests skipped unless env 'TF_ACC' set")
	}

	// ruleID pins the id the API assigns at create time across every step.
	var ruleID string
	var ruleIDRecorded bool

	// Create and Read testing
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckGoneAfterDestroy("pangolin_rule", testAccCheckRuleGone),
		Steps: []resource.TestStep{
			{
				// Create and Read testing
				Config: testAccRuleConfigBasic(),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccRuleIDUnchanged("pangolin_rule.test", &ruleID, &ruleIDRecorded),
					resource.TestCheckResourceAttr("pangolin_rule.test", "action", "DROP"),
					resource.TestCheckResourceAttr("pangolin_rule.test", "match", "CIDR"),
					resource.TestCheckResourceAttr("pangolin_rule.test", "value", "100.0.0.0/24"),
					resource.TestCheckResourceAttr("pangolin_rule.test", "priority", "1"),
					resource.TestCheckResourceAttr("pangolin_rule.test", "enabled", "true"),
					resource.TestCheckResourceAttrSet("pangolin_rule.test", "resource_id"),
					resource.TestCheckResourceAttrSet("pangolin_rule.test", "id"),
				),
			},
			{
				// Update and Read testing
				Config: testAccRuleConfigUpdated(),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccRuleIDUnchanged("pangolin_rule.test", &ruleID, &ruleIDRecorded),
					resource.TestCheckResourceAttr("pangolin_rule.test", "priority", "0"),
					resource.TestCheckResourceAttr("pangolin_rule.test", "enabled", "false"),
					resource.TestCheckResourceAttr("pangolin_rule.test", "action", "ACCEPT"),
					// match and value stay put across the update; together with the
					// unchanged id (testAccRuleIDUnchanged) a silent destroy+recreate
					// can no longer pass this test.
					resource.TestCheckResourceAttr("pangolin_rule.test", "match", "CIDR"),
					resource.TestCheckResourceAttr("pangolin_rule.test", "value", "100.0.0.0/24"),
				),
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
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckGoneAfterDestroy("pangolin_rule", testAccCheckRuleGone),
		Steps: []resource.TestStep{
			{
				// Create and Read testing
				Config: testAccRuleConfigRegion(),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("pangolin_rule.test", "action", "DROP"),
					resource.TestCheckResourceAttr("pangolin_rule.test", "match", "REGION"),
					resource.TestCheckResourceAttr("pangolin_rule.test", "value", "021"),
					resource.TestCheckResourceAttr("pangolin_rule.test", "priority", "2"),
					resource.TestCheckResourceAttrSet("pangolin_rule.test", "id"),
				),
			},
		},
	})
}

// testAccRuleIDUnchanged records the rule id the first time it runs and fails
// if any later step sees a different one. The docs now tell users to address a
// rule as resource_id/rule_id (docs/resources/rule.md "## Import", from
// examples/resources/pangolin_rule/import.sh), so an id that silently changes
// across update would break import for real users even though the plan looks
// clean.
func testAccRuleIDUnchanged(resourceName string, seen *string, recorded *bool) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		for _, module := range s.Modules {
			for key, resourceState := range module.Resources {
				if key != resourceName || resourceState.Type != "pangolin_rule" {
					continue
				}

				if resourceState.Primary == nil {
					return fmt.Errorf("rule %q has no primary state instance", resourceName)
				}

				if !*recorded {
					*recorded = true
					*seen = resourceState.Primary.ID
					return nil
				}

				if *seen != resourceState.Primary.ID {
					return fmt.Errorf(
						"rule %q id changed from %q to %q across steps; import identifiers are resource_id/rule_id, so the id must survive update",
						resourceName,
						*seen,
						resourceState.Primary.ID,
					)
				}

				return nil
			}
		}

		return fmt.Errorf("no pangolin_rule entry %q found in state", resourceName)
	}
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
					return "", fmt.Errorf("rule %q has no primary state instance", resourceName)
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

func testAccRuleConfigBasic() string {
	return fmt.Sprintf(`
provider "pangolin" {
    base_url = %[1]q
    token    = %[2]q
}

resource "pangolin_resource" "test" {
    org_id      = %[3]q
    name        = "test-rules-app"
    mode        = "http"
    subdomain   = "test-rules"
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
`, testURL, testToken, testOrgID)
}

func testAccRuleConfigUpdated() string {
	return fmt.Sprintf(`
provider "pangolin" {
    base_url = %[1]q
    token    = %[2]q
}

resource "pangolin_resource" "test" {
    org_id      = %[3]q
    name        = "test-rules-app"
    mode        = "http"
    subdomain   = "test-rules"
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
`, testURL, testToken, testOrgID)
}

func testAccRuleConfigRegion() string {
	return fmt.Sprintf(`
provider "pangolin" {
    base_url = %[1]q
    token    = %[2]q
}

resource "pangolin_resource" "test" {
    org_id      = %[3]q
    name        = "test-rules-region-app"
    mode        = "http"
    subdomain   = "test-rules-region"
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
`, testURL, testToken, testOrgID)
}
