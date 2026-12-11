package provider

import (
	"context"
	"fmt"
	"math/big"
	"os"
	"regexp"
	"strconv"
	"testing"

	"github.com/gmpinder/terraform-provider-pangolin/internal/client"
	"github.com/hashicorp/terraform-plugin-testing/compare"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
)

func TestAccAiBudget_Basic(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("Acceptance tests skipped unless env 'TF_ACC' set")
	}

	// The org-wide fixture carries no name and no identity, so no random
	// token is needed: parallel runs get independent budgets by their own
	// server-assigned ids.
	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckGoneAfterDestroy("pangolin_ai_budget", testAccCheckAiBudgetGone),
		Steps: []resource.TestStep{
			// Create and Read testing: an org-wide budget leaving period,
			// enforcement, and enabled to the server defaults of
			// monthly/hard, per the signed-off schema contract.
			{
				Config: testAccAiBudgetConfigBasic(),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("pangolin_ai_budget.test", tfjsonpath.New("org_id"), knownvalue.StringExact(testOrgID)),
					statecheck.ExpectKnownValue("pangolin_ai_budget.test", tfjsonpath.New("amount"), knownvalue.NumberExact(big.NewFloat(100))),
					statecheck.ExpectKnownValue("pangolin_ai_budget.test", tfjsonpath.New("unit"), knownvalue.StringExact("usd")),
					statecheck.ExpectKnownValue("pangolin_ai_budget.test", tfjsonpath.New("period"), knownvalue.StringExact("monthly")),
					statecheck.ExpectKnownValue("pangolin_ai_budget.test", tfjsonpath.New("enforcement"), knownvalue.StringExact("hard")),
					statecheck.ExpectKnownValue("pangolin_ai_budget.test", tfjsonpath.New("enabled"), knownvalue.Bool(true)),
					statecheck.ExpectKnownValue("pangolin_ai_budget.test", tfjsonpath.New("id"), knownvalue.NotNull()),
					// An org-wide budget sets no scope attribute.
					statecheck.ExpectKnownValue("pangolin_ai_budget.test", tfjsonpath.New("provider_id"), knownvalue.Null()),
				},
			},
			// Update and Read testing: amount, period, enforcement, and
			// enabled all flip.
			{
				Config: testAccAiBudgetConfigUpdated(),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("pangolin_ai_budget.test", tfjsonpath.New("amount"), knownvalue.NumberExact(big.NewFloat(250))),
					statecheck.ExpectKnownValue("pangolin_ai_budget.test", tfjsonpath.New("unit"), knownvalue.StringExact("usd")),
					statecheck.ExpectKnownValue("pangolin_ai_budget.test", tfjsonpath.New("period"), knownvalue.StringExact("yearly")),
					statecheck.ExpectKnownValue("pangolin_ai_budget.test", tfjsonpath.New("enforcement"), knownvalue.StringExact("soft")),
					statecheck.ExpectKnownValue("pangolin_ai_budget.test", tfjsonpath.New("enabled"), knownvalue.Bool(true)),
				},
			},
			// Import testing: the id is the numeric budget id, so the default
			// import identifier from state suffices.
			{
				ResourceName:      "pangolin_ai_budget.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

// TestAccAiBudget_Scoped covers the example scopes: a provider-scoped USD
// budget and a token-unit yearly budget, mirroring
// examples/resources/pangolin_ai_budget/resource.tf.
func TestAccAiBudget_Scoped(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("Acceptance tests skipped unless env 'TF_ACC' set")
	}

	rName := testRandToken()
	providerName := fmt.Sprintf("Scoped Budget Provider %s", rName)
	roleName := fmt.Sprintf("Scoped Budget Role %s", rName)

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckGoneAfterDestroy("pangolin_ai_budget", testAccCheckAiBudgetGone),
		Steps: []resource.TestStep{
			{
				Config: testAccAiBudgetConfigScoped(providerName, roleName),
				ConfigStateChecks: []statecheck.StateCheck{
					// The provider-scoped monthly hard budget.
					statecheck.ExpectKnownValue("pangolin_ai_budget.provider", tfjsonpath.New("amount"), knownvalue.NumberExact(big.NewFloat(100))),
					statecheck.ExpectKnownValue("pangolin_ai_budget.provider", tfjsonpath.New("unit"), knownvalue.StringExact("usd")),
					statecheck.ExpectKnownValue("pangolin_ai_budget.provider", tfjsonpath.New("period"), knownvalue.StringExact("monthly")),
					statecheck.ExpectKnownValue("pangolin_ai_budget.provider", tfjsonpath.New("enforcement"), knownvalue.StringExact("hard")),
					statecheck.CompareValuePairs("pangolin_ai_budget.provider", tfjsonpath.New("provider_id"), "pangolin_ai_provider.test", tfjsonpath.New("id"), compare.ValuesSame()),
					// The role-scoped yearly tokens budget.
					statecheck.ExpectKnownValue("pangolin_ai_budget.role", tfjsonpath.New("amount"), knownvalue.NumberExact(big.NewFloat(10000000))),
					statecheck.ExpectKnownValue("pangolin_ai_budget.role", tfjsonpath.New("unit"), knownvalue.StringExact("tokens")),
					statecheck.ExpectKnownValue("pangolin_ai_budget.role", tfjsonpath.New("period"), knownvalue.StringExact("yearly")),
					statecheck.ExpectKnownValue("pangolin_ai_budget.role", tfjsonpath.New("enforcement"), knownvalue.StringExact("soft")),
					statecheck.CompareValuePairs("pangolin_ai_budget.role", tfjsonpath.New("role_id"), "pangolin_role.test", tfjsonpath.New("id"), compare.ValuesSame()),
				},
			},
			// Regression: switching scope from provider_id to role_id in a
			// single update must apply cleanly. The (role, usd, monthly)
			// shape cannot collide with the role fixture's
			// (role, tokens, yearly) uniqueness key.
			{
				Config: testAccAiBudgetConfigScopedSwitched(providerName, roleName),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("pangolin_ai_budget.provider", tfjsonpath.New("provider_id"), knownvalue.Null()),
					statecheck.CompareValuePairs("pangolin_ai_budget.provider", tfjsonpath.New("role_id"), "pangolin_role.test", tfjsonpath.New("id"), compare.ValuesSame()),
					statecheck.ExpectKnownValue("pangolin_ai_budget.provider", tfjsonpath.New("amount"), knownvalue.NumberExact(big.NewFloat(100))),
					statecheck.ExpectKnownValue("pangolin_ai_budget.provider", tfjsonpath.New("unit"), knownvalue.StringExact("usd")),
					statecheck.ExpectKnownValue("pangolin_ai_budget.provider", tfjsonpath.New("period"), knownvalue.StringExact("monthly")),
				},
			},
			// Regression: clearing both scope attributes turns the budget
			// org-wide. The (org-wide, tokens, monthly) shape is unique
			// against every other org-wide shape in this file: Basic is
			// monthly/usd and Disappears is weekly/usd.
			{
				Config: testAccAiBudgetConfigScopedCleared(providerName, roleName),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("pangolin_ai_budget.provider", tfjsonpath.New("provider_id"), knownvalue.Null()),
					statecheck.ExpectKnownValue("pangolin_ai_budget.provider", tfjsonpath.New("role_id"), knownvalue.Null()),
					statecheck.ExpectKnownValue("pangolin_ai_budget.provider", tfjsonpath.New("amount"), knownvalue.NumberExact(big.NewFloat(20000000))),
					statecheck.ExpectKnownValue("pangolin_ai_budget.provider", tfjsonpath.New("unit"), knownvalue.StringExact("tokens")),
					statecheck.ExpectKnownValue("pangolin_ai_budget.provider", tfjsonpath.New("period"), knownvalue.StringExact("monthly")),
					statecheck.ExpectKnownValue("pangolin_ai_budget.provider", tfjsonpath.New("enforcement"), knownvalue.StringExact("soft")),
				},
			},
		},
	})
}

// TestAccAiBudget_MultipleScopes proves at most one scope attribute may be
// configured: setting provider_id and role_id together must be rejected at
// validation time.
func TestAccAiBudget_MultipleScopes(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("Acceptance tests skipped unless env 'TF_ACC' set")
	}

	rName := testRandToken()
	providerName := fmt.Sprintf("Multi Scope Provider %s", rName)
	roleName := fmt.Sprintf("Multi Scope Role %s", rName)

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:      testAccAiBudgetConfigMultipleScopes(providerName, roleName),
				ExpectError: regexp.MustCompile(`(?i)(at most one|no more than one)`),
			},
		},
	})
}

func testAccAiBudgetConfigBasic() string {
	return fmt.Sprintf(`
provider "pangolin" {
	base_url = %[1]q
	token    = %[2]q
}

resource "pangolin_ai_budget" "test" {
	org_id = %[3]q
	amount = 100
	unit   = "usd"
}
`, testURL, testToken, testOrgID)
}

func testAccAiBudgetConfigUpdated() string {
	return fmt.Sprintf(`
provider "pangolin" {
	base_url = %[1]q
	token    = %[2]q
}

resource "pangolin_ai_budget" "test" {
	org_id      = %[3]q
	amount      = 250
	unit        = "usd"
	period      = "yearly"
	enforcement = "soft"
	enabled     = true
}
`, testURL, testToken, testOrgID)
}

// testAccAiBudgetConfigDisappears is the Disappears fixture: the server
// enforces a unique (scope, unit, period) combination, so running the
// default monthly/usd org-wide shape would 409 against TestAccAiBudget_Basic
// when the parallel tests race. Weekly/usd org-wide is distinct from every
// other combination in this file.
func testAccAiBudgetConfigDisappears() string {
	return fmt.Sprintf(`
provider "pangolin" {
	base_url = %[1]q
	token    = %[2]q
}

resource "pangolin_ai_budget" "test" {
	org_id = %[3]q
	amount = 100
	unit   = "usd"
	period = "weekly"
}
`, testURL, testToken, testOrgID)
}

func testAccAiBudgetConfigScoped(providerName, roleName string) string {
	return fmt.Sprintf(`
provider "pangolin" {
	base_url = %[1]q
	token    = %[2]q
}

resource "pangolin_ai_provider" "test" {
	org_id       = %[3]q
	name         = %[4]q
	type         = "openai"
	api_key      = "sk-budget-test"
	upstream_url = "https://api.openai.com/v1"
	enabled      = true
}

resource "pangolin_role" "test" {
	org_id      = %[3]q
	name        = %[5]q
	description = "Scope fixture for AI budgets"
}

resource "pangolin_ai_budget" "provider" {
	org_id      = %[3]q
	provider_id = pangolin_ai_provider.test.id
	amount      = 100
	unit        = "usd"
	period      = "monthly"
	enforcement = "hard"
}

resource "pangolin_ai_budget" "role" {
	org_id      = %[3]q
	role_id     = pangolin_role.test.id
	amount      = 10000000
	unit        = "tokens"
	period      = "yearly"
	enforcement = "soft"
}
`, testURL, testToken, testOrgID, providerName, roleName)
}

// testAccAiBudgetConfigScopedSwitched drops the provider_id line and adds
// role_id to pangolin_ai_budget.provider in one update: the provider must
// carry the scope swap through the PATCH cleanly. The role fixture budget is
// untouched.
func testAccAiBudgetConfigScopedSwitched(providerName, roleName string) string {
	return fmt.Sprintf(`
provider "pangolin" {
	base_url = %[1]q
	token    = %[2]q
}

resource "pangolin_ai_provider" "test" {
	org_id       = %[3]q
	name         = %[4]q
	type         = "openai"
	api_key      = "sk-budget-test"
	upstream_url = "https://api.openai.com/v1"
	enabled      = true
}

resource "pangolin_role" "test" {
	org_id      = %[3]q
	name        = %[5]q
	description = "Scope fixture for AI budgets"
}

resource "pangolin_ai_budget" "provider" {
	org_id      = %[3]q
	role_id     = pangolin_role.test.id
	amount      = 100
	unit        = "usd"
	period      = "monthly"
	enforcement = "hard"
}

resource "pangolin_ai_budget" "role" {
	org_id      = %[3]q
	role_id     = pangolin_role.test.id
	amount      = 10000000
	unit        = "tokens"
	period      = "yearly"
	enforcement = "soft"
}
`, testURL, testToken, testOrgID, providerName, roleName)
}

// testAccAiBudgetConfigScopedCleared removes both scope attributes from
// pangolin_ai_budget.provider so the update must land as an org-wide budget,
// and retunes unit/period to tokens/monthly so the org-wide shape stays
// unique against the other org-wide fixtures in this file.
func testAccAiBudgetConfigScopedCleared(providerName, roleName string) string {
	return fmt.Sprintf(`
provider "pangolin" {
	base_url = %[1]q
	token    = %[2]q
}

resource "pangolin_ai_provider" "test" {
	org_id       = %[3]q
	name         = %[4]q
	type         = "openai"
	api_key      = "sk-budget-test"
	upstream_url = "https://api.openai.com/v1"
	enabled      = true
}

resource "pangolin_role" "test" {
	org_id      = %[3]q
	name        = %[5]q
	description = "Scope fixture for AI budgets"
}

resource "pangolin_ai_budget" "provider" {
	org_id      = %[3]q
	amount      = 20000000
	unit        = "tokens"
	period      = "monthly"
	enforcement = "soft"
}

resource "pangolin_ai_budget" "role" {
	org_id      = %[3]q
	role_id     = pangolin_role.test.id
	amount      = 10000000
	unit        = "tokens"
	period      = "yearly"
	enforcement = "soft"
}
`, testURL, testToken, testOrgID, providerName, roleName)
}

func testAccAiBudgetConfigMultipleScopes(providerName, roleName string) string {
	return fmt.Sprintf(`
provider "pangolin" {
	base_url = %[1]q
	token    = %[2]q
}

resource "pangolin_ai_provider" "test" {
	org_id       = %[3]q
	name         = %[4]q
	type         = "openai"
	api_key      = "sk-budget-test"
	upstream_url = "https://api.openai.com/v1"
	enabled      = true
}

resource "pangolin_role" "test" {
	org_id      = %[3]q
	name        = %[5]q
	description = "Scope fixture for AI budgets"
}

resource "pangolin_ai_budget" "test" {
	org_id      = %[3]q
	provider_id = pangolin_ai_provider.test.id
	role_id     = pangolin_role.test.id
	amount      = 100
	unit        = "usd"
}
`, testURL, testToken, testOrgID, providerName, roleName)
}

// testAccDeleteAiBudgetOutOfBand issues the DELETE a non-Terraform actor would
// issue for the AI budget held in state: its own numeric id.
func testAccDeleteAiBudgetOutOfBand(ctx context.Context, id string, attributes map[string]string) error {
	own, err := strconv.ParseInt(id, 10, 64)
	if err != nil {
		return fmt.Errorf("AI budget id %q is not an integer", id)
	}

	return client.NewClient(testURL, testToken).DeleteAiBudget(ctx, int(own))
}

// testAccAiBudgetDisappearsChecks asserts the budget's attributes for the
// Disappears fixture. The out-of-band delete is added only by the step that
// expects a non-empty plan afterwards.
func testAccAiBudgetDisappearsChecks() []statecheck.StateCheck {
	return []statecheck.StateCheck{
		statecheck.ExpectKnownValue("pangolin_ai_budget.test", tfjsonpath.New("org_id"), knownvalue.StringExact(testOrgID)),
		statecheck.ExpectKnownValue("pangolin_ai_budget.test", tfjsonpath.New("amount"), knownvalue.NumberExact(big.NewFloat(100))),
		statecheck.ExpectKnownValue("pangolin_ai_budget.test", tfjsonpath.New("unit"), knownvalue.StringExact("usd")),
		statecheck.ExpectKnownValue("pangolin_ai_budget.test", tfjsonpath.New("period"), knownvalue.StringExact("weekly")),
		statecheck.ExpectKnownValue("pangolin_ai_budget.test", tfjsonpath.New("id"), knownvalue.NotNull()),
	}
}

// The out-of-band delete proves Read removes state and that CheckDestroy must
// tolerate a DELETE answering 404.
func TestAccAiBudget_Disappears(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("Acceptance tests skipped unless env 'TF_ACC' set")
	}

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				// Create and Read testing. The out-of-band delete in the state
				// checks makes this step's final plan non-empty: the budget must
				// be recreated. Disappears scenario:
				// https://developer.hashicorp.com/terraform/plugin/testing/testing-patterns#disappears-scenario
				Config: testAccAiBudgetConfigDisappears(),
				ConfigStateChecks: append(testAccAiBudgetDisappearsChecks(),
					testAccDeleteOutOfBandStateCheck("pangolin_ai_budget", "pangolin_ai_budget.test", testAccDeleteAiBudgetOutOfBand),
				),
				ExpectNonEmptyPlan: true,
			},
			{
				// Recreate the budget the out-of-band delete removed, exercising
				// the Read not-found path.
				Config:            testAccAiBudgetConfigDisappears(),
				ConfigStateChecks: testAccAiBudgetDisappearsChecks(),
			},
		},
		// Destroy testing: the budget must be verifiably absent from the API
		// afterwards, and a second DELETE answering 404 must not fail.
		CheckDestroy: testAccCheckGoneAfterDestroy("pangolin_ai_budget", testAccCheckAiBudgetGone),
	})
}

// testAccCheckAiBudgetGone asks the API for the AI budget and returns nil only
// when the lookup answers not-found, proving destroy actually removed it.
func testAccCheckAiBudgetGone(id string, attributes map[string]string) error {
	own, err := strconv.ParseInt(id, 10, 64)
	if err != nil {
		return fmt.Errorf("AI budget id %q is not an integer", id)
	}

	c := client.NewClient(testURL, testToken)
	if _, err := c.GetAiBudget(context.Background(), int(own)); err == nil {
		return fmt.Errorf("AI budget %q still exists on the API", id)
	} else if !client.IsNotFound(err) {
		return err
	}

	return nil
}
