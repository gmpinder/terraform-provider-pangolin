package provider

import (
	"fmt"
	"os"
	"testing"

	"github.com/gmpinder/terraform-provider-pangolin/internal/client"
	"github.com/hashicorp/terraform-plugin-testing/compare"
	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
)

// testAccRulePagingCount is one more than the client's page size, so
// ListRules must advance its offset past the first page and terminate on
// the short second page. Which rule lands past the first page depends on
// creation order, so the regression guard is the step's ExpectEmptyPlan:
// a non-paging ListRules scan-misses some rule and leaves recreate churn.
const testAccRulePagingCount = client.RULE_PAGE_SIZE + 1

func TestAccRule_Paging(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("Acceptance tests skipped unless env 'TF_ACC' set")
	}

	rName := acctest.RandStringFromCharSet(10, acctest.CharSetAlphaNum)
	// The last rule is pinned by address only to assert its attributes; which
	// rule sits past the first page depends on creation order, so the
	// regression guard is the step's ExpectEmptyPlan, not this address.
	lastName := fmt.Sprintf("pangolin_rule.rule_%d", testAccRulePagingCount-1)

	// Paging regression: with more rules than the client's page size, Read of
	// the last rule must resolve it rather than scan-miss into NotFoundError,
	// which would remove it from state and leave a recreate in the final plan.
	// The harness already fails on a non-empty final plan; the explicit
	// ExpectEmptyPlan documents the no-churn requirement.
	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				// Create and Read testing: every rule applies, and the last one
				// resolves in state with its expected attributes.
				Config: testAccRuleConfigPaging(rName),
				ConfigStateChecks: []statecheck.StateCheck{
					// If Read scan-missed the last rule, Read would remove it
					// from state and every check below would fail.
					statecheck.ExpectKnownValue(lastName, tfjsonpath.New("id"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue(lastName, tfjsonpath.New("action"), knownvalue.StringExact("DROP")),
					statecheck.ExpectKnownValue(lastName, tfjsonpath.New("match"), knownvalue.StringExact("PATH")),
					statecheck.ExpectKnownValue(lastName, tfjsonpath.New("value"), knownvalue.StringExact(fmt.Sprintf("/paging-rule-%d", testAccRulePagingCount-1))),
					statecheck.ExpectKnownValue(lastName, tfjsonpath.New("priority"), knownvalue.Int32Exact(testAccRulePagingCount-1)),
					statecheck.ExpectKnownValue(lastName, tfjsonpath.New("enabled"), knownvalue.Bool(true)),
					// The rule is attached to the parent, not recreated under
					// a fresh id.
					statecheck.CompareValuePairs(lastName, tfjsonpath.New("resource_id"), "pangolin_resource.test", tfjsonpath.New("id"), compare.ValuesSame()),
				},
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PostApplyPostRefresh: []plancheck.PlanCheck{
						// No recreate churn: all rules survived refresh, so
						// paging resolved the last rule on Read.
						plancheck.ExpectEmptyPlan(),
					},
				},
			},
		},
		CheckDestroy: testAccCheckGoneAfterDestroy("pangolin_rule", testAccCheckRuleGone),
	})
}

// testAccRuleConfigPaging builds one HTTP resource plus testAccRulePagingCount
// numbered rules on it, enough to exceed the client's page size so ListRules
// must page. Each rule gets a distinct PATH value and a priority equal to its
// index, so the last rule, rule_<testAccRulePagingCount-1>, is also the
// highest-priority one.
func testAccRuleConfigPaging(subdomain string) string {
	config := fmt.Sprintf(`
provider "pangolin" {
    base_url = %[1]q
    token    = %[2]q
}

resource "pangolin_resource" "test" {
    org_id      = %[3]q
    name        = "test-paging-%[4]s"
    mode        = "http"
    subdomain   = %[4]q
    domain_id   = "local"
    apply_rules = true
}
`, testURL, testToken, testOrgID, subdomain)

	for i := 0; i < testAccRulePagingCount; i++ {
		config += fmt.Sprintf(`
resource "pangolin_rule" "rule_%d" {
    resource_id = pangolin_resource.test.id
    action      = "DROP"
    match       = "PATH"
    value       = "/paging-rule-%d"
    priority    = %d
}
`, i, i, i)
	}

	return config
}
