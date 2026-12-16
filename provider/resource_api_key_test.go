package provider

import (
	"context"
	"fmt"
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/gmpinder/terraform-provider-pangolin/internal/client"
	"github.com/hashicorp/terraform-plugin-testing/compare"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
	"github.com/hashicorp/terraform-plugin-testing/tfversion"
)

// TestAccApiKey_Basic covers both signed-off example states in
// examples/resources/pangolin_api_key/resource.tf — an inert key (org_id and
// name only) and a key with actions granted — plus the actions lifecycle the
// schema reaches: granting actions to an inert key, replacing a configured
// set, and the documented no-op when a previously configured actions
// attribute is removed. Import testing closes the run.
func TestAccApiKey_Basic(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("Acceptance tests skipped unless env 'TF_ACC' set")
	}

	// The key name embeds a random token so parallel runs never share the
	// fixture identity.
	rName := testRandToken()
	name := fmt.Sprintf("Integration key %s", rName)

	// The ai_gateway example's action set. Every id is confirmed to exist
	// in the server's ActionsEnum.
	aiActions := []string{"createAiProvider", "listAiProviders", "createAiModel", "listAiModels"}
	// The replacement set: POST actions replaces the key's whole grant, so
	// after this step none of aiActions may remain. Both ids are probed-good
	// ActionsEnum entries.
	replacementActions := []string{"listSites", "listApiKeys"}

	// keyID pins the string apiKeyId across every step so a silent
	// destroy+recreate cannot pass while the plan looks clean: only actions
	// change between steps, and org_id and name — the replacement-forcing
	// attributes — stay put.
	keyID := statecheck.CompareValue(compare.ValuesSame())

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		// ExpectSensitiveValue needs terraform show -json to report the
		// sensitive flag, which 1.4.6 fixed.
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.SkipBelow(tfversion.Version1_4_6),
		},
		CheckDestroy: testAccCheckGoneAfterDestroy("pangolin_api_key", testAccCheckApiKeyGone),
		Steps: []resource.TestStep{
			// Create and Read testing: the inert example state. Keys are
			// created inert — with actions omitted no actions POST is sent —
			// so the computed actions records the server's empty grant as an
			// empty set: GET actions answers 200 with an empty array for a
			// zero-action key, never 404.
			{
				Config: testAccApiKeyConfig(name),
				ConfigStateChecks: []statecheck.StateCheck{
					keyID.AddStateValue("pangolin_api_key.test", tfjsonpath.New("id")),
					statecheck.ExpectKnownValue("pangolin_api_key.test", tfjsonpath.New("org_id"), knownvalue.StringExact(testOrgID)),
					statecheck.ExpectKnownValue("pangolin_api_key.test", tfjsonpath.New("name"), knownvalue.StringExact(name)),
					statecheck.ExpectKnownValue("pangolin_api_key.test", tfjsonpath.New("id"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue("pangolin_api_key.test", tfjsonpath.New("actions"), knownvalue.SetSizeExact(0)),
					// The plaintext is handed out exactly once, at create;
					// no later read returns it. What create records is the
					// composite bearer "<apiKeyId>.<secret>" the server
					// authenticates with: exactly one dot, and the part
					// before it equals the resource id.
					statecheck.ExpectKnownValue("pangolin_api_key.test", tfjsonpath.New("api_key"), knownvalue.NotNull()),
					statecheck.ExpectSensitiveValue("pangolin_api_key.test", tfjsonpath.New("api_key")),
					testAccCheckApiKeyCompositeBearer("pangolin_api_key.test"),
					// last_chars carries the plaintext's last four characters.
					statecheck.ExpectKnownValue("pangolin_api_key.test", tfjsonpath.New("last_chars"), knownvalue.StringRegexp(regexp.MustCompile(`^.{4}$`))),
					// created_at is the ISO-8601 string the API returns, not
					// epoch millis.
					statecheck.ExpectKnownValue("pangolin_api_key.test", tfjsonpath.New("created_at"), knownvalue.StringRegexp(regexp.MustCompile(`^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}`))),
				},
			},
			// Update and Read testing: grant the ai_gateway example's action
			// set to the inert key. The POST replaces the whole (empty)
			// grant; the id (keyID above) holds because only actions change.
			{
				Config: testAccApiKeyConfigWithActions(name, aiActions),
				ConfigStateChecks: []statecheck.StateCheck{
					keyID.AddStateValue("pangolin_api_key.test", tfjsonpath.New("id")),
					statecheck.ExpectKnownValue("pangolin_api_key.test", tfjsonpath.New("actions"), knownvalue.SetExact(testAccApiKeyActionChecks(aiActions))),
					statecheck.ExpectSensitiveValue("pangolin_api_key.test", tfjsonpath.New("api_key")),
				},
			},
			// Replace testing: a different action set replaces the first one
			// whole — SetExact proves none of aiActions survives.
			{
				Config: testAccApiKeyConfigWithActions(name, replacementActions),
				ConfigStateChecks: []statecheck.StateCheck{
					keyID.AddStateValue("pangolin_api_key.test", tfjsonpath.New("id")),
					statecheck.ExpectKnownValue("pangolin_api_key.test", tfjsonpath.New("actions"), knownvalue.SetExact(testAccApiKeyActionChecks(replacementActions))),
				},
			},
			// Regression guard for the documented no-op: re-applying with
			// the actions attribute removed must keep the existing grant.
			// The server rejects an empty action set, so "revoke all" is
			// impossible; with actions Optional+Computed the removed
			// attribute simply stops driving the plan, and the implicit
			// post-apply plan check proves the provider keeps the grant in
			// state instead of echoing drift or posting an empty set.
			{
				Config: testAccApiKeyConfig(name),
				ConfigStateChecks: []statecheck.StateCheck{
					keyID.AddStateValue("pangolin_api_key.test", tfjsonpath.New("id")),
					statecheck.ExpectKnownValue("pangolin_api_key.test", tfjsonpath.New("actions"), knownvalue.SetExact(testAccApiKeyActionChecks(replacementActions))),
				},
			},
			// Import testing: examples' import.sh imports by apiKeyId
			// passthrough. There is no single-key GET — the resource's Read
			// lists the org's keys and filters — and the plaintext api_key
			// is never returned after create, so an imported key records it
			// null and verify must ignore it. Everything else, including the
			// retained actions set, must import equal.
			{
				ResourceName:            "pangolin_api_key.test",
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"api_key"},
			},
		},
	})
}

// TestAccApiKey_NameChangeReplaces pins the schema's forces-replacement on
// name: there is no update endpoint for an Integration API key, so renaming
// the key must destroy and recreate it under a new apiKeyId. The ValuesDiffer
// comparer fails when the id survives the rename, which would mean the
// provider updated in place.
func TestAccApiKey_NameChangeReplaces(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("Acceptance tests skipped unless env 'TF_ACC' set")
	}

	// The key names embed a random token so parallel runs never share the
	// fixture identity.
	rName := testRandToken()
	name := fmt.Sprintf("Rename key %s", rName)
	renamedName := fmt.Sprintf("Renamed key %s", rName)

	// keyID must differ across the rename: a replacement mints a new
	// apiKeyId, while an in-place update would keep the old one. The
	// comparer passes trivially on its first recorded value.
	keyID := statecheck.CompareValue(compare.ValuesDiffer())

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckGoneAfterDestroy("pangolin_api_key", testAccCheckApiKeyGone),
		Steps: []resource.TestStep{
			{
				Config: testAccApiKeyConfig(name),
				ConfigStateChecks: []statecheck.StateCheck{
					keyID.AddStateValue("pangolin_api_key.test", tfjsonpath.New("id")),
					statecheck.ExpectKnownValue("pangolin_api_key.test", tfjsonpath.New("name"), knownvalue.StringExact(name)),
					statecheck.ExpectKnownValue("pangolin_api_key.test", tfjsonpath.New("id"), knownvalue.NotNull()),
				},
			},
			{
				Config: testAccApiKeyConfig(renamedName),
				ConfigStateChecks: []statecheck.StateCheck{
					keyID.AddStateValue("pangolin_api_key.test", tfjsonpath.New("id")),
					statecheck.ExpectKnownValue("pangolin_api_key.test", tfjsonpath.New("name"), knownvalue.StringExact(renamedName)),
					statecheck.ExpectKnownValue("pangolin_api_key.test", tfjsonpath.New("id"), knownvalue.NotNull()),
				},
			},
		},
	})
}

// testAccApiKeyDisappearsChecks asserts the inert key's attributes for the
// disappears fixture. The out-of-band delete is added only by the step that
// expects a non-empty plan afterwards.
func testAccApiKeyDisappearsChecks(name string) []statecheck.StateCheck {
	return []statecheck.StateCheck{
		statecheck.ExpectKnownValue("pangolin_api_key.test", tfjsonpath.New("name"), knownvalue.StringExact(name)),
		statecheck.ExpectKnownValue("pangolin_api_key.test", tfjsonpath.New("id"), knownvalue.NotNull()),
		// The inert fixture never configures actions; Read records the
		// server's empty grant as an empty set.
		statecheck.ExpectKnownValue("pangolin_api_key.test", tfjsonpath.New("actions"), knownvalue.SetSizeExact(0)),
	}
}

// testAccDeleteApiKeyOutOfBand issues the DELETE a non-Terraform actor would
// issue for the Integration API key held in state: the org the key belongs
// to and the key's own apiKeyId.
func testAccDeleteApiKeyOutOfBand(ctx context.Context, id string, attributes map[string]string) error {
	orgID := attributes["org_id"]
	if orgID == "" {
		return fmt.Errorf("API key %q has no org_id in state", id)
	}

	return client.NewClient(testURL, testToken).DeleteApiKey(ctx, orgID, id)
}

// The out-of-band delete proves Read removes state and that CheckDestroy must
// tolerate a DELETE answering 404.
func TestAccApiKey_Disappears(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("Acceptance tests skipped unless env 'TF_ACC' set")
	}

	// The key name embeds a random token so parallel runs never share the
	// fixture identity.
	rName := testRandToken()
	name := fmt.Sprintf("Disappears integration key %s", rName)

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				// Create and Read testing. The out-of-band delete in the state
				// checks makes this step's final plan non-empty: the key must
				// be recreated. Disappears scenario:
				// https://developer.hashicorp.com/terraform/plugin/testing/testing-patterns#disappears-scenario
				// The name below must match testAccApiKeyDisappearsChecks.
				Config: testAccApiKeyConfig(name),
				ConfigStateChecks: append(testAccApiKeyDisappearsChecks(name),
					testAccDeleteOutOfBandStateCheck("pangolin_api_key", "pangolin_api_key.test", testAccDeleteApiKeyOutOfBand),
				),
				ExpectNonEmptyPlan: true,
			},
			{
				// Recreate the key the out-of-band delete removed, exercising
				// the Read not-found path.
				Config:            testAccApiKeyConfig(name),
				ConfigStateChecks: testAccApiKeyDisappearsChecks(name),
			},
		},
		// Destroy testing: the key must be verifiably absent from the API
		// afterwards, and a second DELETE answering 404 must not fail.
		CheckDestroy: testAccCheckGoneAfterDestroy("pangolin_api_key", testAccCheckApiKeyGone),
	})
}

// TestAccApiKey_EmptyActionsExpectError proves the empty-set guard: an
// explicitly configured empty actions set must be rejected at validation
// time, before the provider ever calls the API, so no key is created.
func TestAccApiKey_EmptyActionsExpectError(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("Acceptance tests skipped unless env 'TF_ACC' set")
	}

	// The key name embeds a random token so parallel runs never share the
	// fixture identity.
	rName := testRandToken()
	name := fmt.Sprintf("Empty actions key %s", rName)

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckGoneAfterDestroy("pangolin_api_key", testAccCheckApiKeyGone),
		Steps: []resource.TestStep{
			{
				Config:      testAccApiKeyConfigEmptyActions(name),
				ExpectError: regexp.MustCompile(`(?i)actions must list at least one action id`),
			},
		},
	})
}

// testAccCheckApiKeyGone proves destroy actually removed the key. There is no
// single-key GET for Integration API keys, so the check lists the org's keys
// and fails only when the id still appears. It does a single listing pass
// instead of paging until an empty page like the resource's Read — sufficient
// at fixture scale, because the fixture org holds only transient test keys
// and the endpoint's default limit is 1000. The fixture root key is hidden
// from that listing, so every entry is a key a test created.
func testAccCheckApiKeyGone(id string, attributes map[string]string) error {
	orgID := attributes["org_id"]
	if orgID == "" {
		return fmt.Errorf("API key %q has no org_id in state", id)
	}

	c := client.NewClient(testURL, testToken)
	keys, _, err := c.ListApiKeys(context.Background(), orgID, nil)
	if err != nil {
		return err
	}

	for _, key := range keys {
		if key.ID == id {
			return fmt.Errorf("API key %q still exists on the API", id)
		}
	}

	return nil
}

// testAccApiKeyConfig is the inert example state: org_id and name only, no
// actions attribute, so the provider sends no actions POST and the key stays
// without permissions.
func testAccApiKeyConfig(name string) string {
	return fmt.Sprintf(`
provider "pangolin" {
  base_url = %[1]q
  token    = %[2]q
}

resource "pangolin_api_key" "test" {
  org_id = %[3]q
  name   = %[4]q
}
`, testURL, testToken, testOrgID, name)
}

// testAccApiKeyConfigWithActions is the granted example state: the actions
// set is POSTed whole at create (the endpoint replaces the grant) and must
// hold at least one id.
func testAccApiKeyConfigWithActions(name string, actions []string) string {
	return fmt.Sprintf(`
provider "pangolin" {
  base_url = %[1]q
  token    = %[2]q
}

resource "pangolin_api_key" "test" {
  org_id  = %[3]q
  name    = %[4]q

  actions = [%[5]s]
}
`, testURL, testToken, testOrgID, name, testAccApiKeyActionList(actions))
}

// testAccApiKeyConfigEmptyActions is the invalid state the ValidateConfig
// guard rejects: an otherwise valid key with an explicitly configured empty
// actions set.
func testAccApiKeyConfigEmptyActions(name string) string {
	return fmt.Sprintf(`
provider "pangolin" {
  base_url = %[1]q
  token    = %[2]q
}

resource "pangolin_api_key" "test" {
  org_id  = %[3]q
  name    = %[4]q

  actions = []
}
`, testURL, testToken, testOrgID, name)
}

// testAccApiKeyActionList renders action ids as an HCL list body so the
// fixtures need no hand-quoted literal.
func testAccApiKeyActionList(actions []string) string {
	quoted := make([]string, 0, len(actions))
	for _, action := range actions {
		quoted = append(quoted, fmt.Sprintf("%q", action))
	}

	return strings.Join(quoted, ", ")
}

// testAccApiKeyActionChecks turns action ids into the element checks of a
// knownvalue.SetExact assertion, which compares sets order-independently.
func testAccApiKeyActionChecks(actions []string) []knownvalue.Check {
	checks := make([]knownvalue.Check, 0, len(actions))
	for _, action := range actions {
		checks = append(checks, knownvalue.StringExact(action))
	}

	return checks
}
