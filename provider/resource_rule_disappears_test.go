package provider

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"testing"

	"github.com/gmpinder/terraform-provider-pangolin/internal/client"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
)

// testAccDeleteRuleOutOfBand issues the DELETE a non-Terraform actor would
// issue for the rule held in state: the parent resource_id and the rule's own
// id.
func testAccDeleteRuleOutOfBand(ctx context.Context, id string, attributes map[string]string) error {
	owner, err := strconv.ParseInt(attributes["resource_id"], 10, 64)
	if err != nil {
		return fmt.Errorf("rule %q has a non-integer resource_id %q", id, attributes["resource_id"])
	}

	own, err := strconv.ParseInt(id, 10, 64)
	if err != nil {
		return fmt.Errorf("rule id %q is not an integer", id)
	}

	return client.NewClient(testURL, testToken).DeleteRule(ctx, owner, own)
}

// testAccRuleDisappearsChecks asserts the rule's five attributes. The
// out-of-band delete is added only by the step that expects a non-empty plan
// afterwards.
func testAccRuleDisappearsChecks() []statecheck.StateCheck {
	return []statecheck.StateCheck{
		statecheck.ExpectKnownValue("pangolin_rule.test", tfjsonpath.New("action"), knownvalue.StringExact("DROP")),
		statecheck.ExpectKnownValue("pangolin_rule.test", tfjsonpath.New("match"), knownvalue.StringExact("CIDR")),
		statecheck.ExpectKnownValue("pangolin_rule.test", tfjsonpath.New("value"), knownvalue.StringExact("100.0.0.0/24")),
		statecheck.ExpectKnownValue("pangolin_rule.test", tfjsonpath.New("priority"), knownvalue.Int32Exact(1)),
		statecheck.ExpectKnownValue("pangolin_rule.test", tfjsonpath.New("enabled"), knownvalue.Bool(true)),
	}
}

// The out-of-band delete proves Read removes state and that CheckDestroy must
// tolerate a DELETE answering 404.
func TestAccRule_Disappears(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("Acceptance tests skipped unless env 'TF_ACC' set")
	}

	// The parent's subdomain and name embed a random token so parallel runs
	// never share the fixture identity.
	rName := testRandToken()

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				// Create and Read testing
				// The out-of-band delete in the state checks makes this step's
				// final plan non-empty: the rule must be recreated. Disappears
				// scenario: https://developer.hashicorp.com/terraform/plugin/testing/testing-patterns#disappears-scenario
				Config: testAccRuleConfigDisappears(rName),
				ConfigStateChecks: append(testAccRuleDisappearsChecks(),
					testAccDeleteOutOfBandStateCheck("pangolin_rule", "pangolin_rule.test", testAccDeleteRuleOutOfBand),
				),
				ExpectNonEmptyPlan: true,
			},
			{
				// Recreate the rule the out-of-band delete removed.
				Config:            testAccRuleConfigDisappears(rName),
				ConfigStateChecks: testAccRuleDisappearsChecks(),
			},
		},
		// Destroy testing: the rule must be verifiably absent from the API
		// afterwards, and a second DELETE answering 404 must not fail.
		CheckDestroy: testAccCheckGoneAfterDestroy("pangolin_rule", testAccCheckRuleGone),
	})
}

func testAccRuleConfigDisappears(rName string) string {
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

// testAccCheckRuleGone asks the API for the rule and returns nil only when the
// lookup answers not-found, proving destroy actually removed it.
func testAccCheckRuleGone(id string, attributes map[string]string) error {
	owner, err := strconv.ParseInt(attributes["resource_id"], 10, 64)
	if err != nil {
		return fmt.Errorf("rule %q has a non-integer resource_id %q", id, attributes["resource_id"])
	}

	own, err := strconv.ParseInt(id, 10, 64)
	if err != nil {
		return fmt.Errorf("rule id %q is not an integer", id)
	}

	c := client.NewClient(testURL, testToken)
	if _, err := c.GetRule(context.Background(), owner, own); err == nil {
		return fmt.Errorf("rule %q still exists on the API", id)
	} else if !client.IsNotFound(err) {
		return err
	}

	return nil
}
