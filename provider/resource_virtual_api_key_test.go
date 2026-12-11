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

func TestAccVirtualApiKey_Basic(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("Acceptance tests skipped unless env 'TF_ACC' set")
	}

	// The key name and description embed a random token so parallel runs
	// never share the fixture identity.
	rName := testRandToken()
	name := fmt.Sprintf("Team-wide key %s", rName)
	description := fmt.Sprintf("Shared key for the AI gateway %s", rName)
	updatedName := fmt.Sprintf("Updated team key %s", rName)
	updatedDescription := fmt.Sprintf("Updated shared key %s", rName)
	subdomain := fmt.Sprintf("test-vak-%s", rName)

	// keyID pins the string id the API assigns at create time across every
	// step so a silent destroy+recreate cannot pass while the plan looks
	// clean.
	keyID := statecheck.CompareValue(compare.ValuesSame())

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		// ExpectSensitiveValue needs terraform show -json to report the
		// sensitive flag, which 1.4.6 fixed.
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.SkipBelow(tfversion.Version1_4_6),
		},
		CheckDestroy: testAccCheckGoneAfterDestroy("pangolin_virtual_api_key", testAccCheckVirtualApiKeyGone),
		Steps: []resource.TestStep{
			// Create and Read testing: the all_resources example shape.
			{
				Config: testAccVirtualApiKeyConfig(name, description),
				ConfigStateChecks: []statecheck.StateCheck{
					keyID.AddStateValue("pangolin_virtual_api_key.test", tfjsonpath.New("id")),
					statecheck.ExpectKnownValue("pangolin_virtual_api_key.test", tfjsonpath.New("org_id"), knownvalue.StringExact(testOrgID)),
					statecheck.ExpectKnownValue("pangolin_virtual_api_key.test", tfjsonpath.New("name"), knownvalue.StringExact(name)),
					statecheck.ExpectKnownValue("pangolin_virtual_api_key.test", tfjsonpath.New("description"), knownvalue.StringExact(description)),
					statecheck.ExpectKnownValue("pangolin_virtual_api_key.test", tfjsonpath.New("all_resources"), knownvalue.Bool(true)),
					statecheck.ExpectKnownValue("pangolin_virtual_api_key.test", tfjsonpath.New("id"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue("pangolin_virtual_api_key.test", tfjsonpath.New("created_at"), knownvalue.NotNull()),
					// A key without valid_for_seconds never expires, so the
					// computed expires_at stays null.
					statecheck.ExpectKnownValue("pangolin_virtual_api_key.test", tfjsonpath.New("expires_at"), knownvalue.Null()),
					statecheck.ExpectSensitiveValue("pangolin_virtual_api_key.test", tfjsonpath.New("secret")),
				},
			},
			// Update and Read testing: name, description, resource_ids, and
			// emails all move while the id (keyID above) holds.
			{
				Config: testAccVirtualApiKeyConfigUpdated(name, updatedName, updatedDescription, subdomain),
				ConfigStateChecks: []statecheck.StateCheck{
					keyID.AddStateValue("pangolin_virtual_api_key.test", tfjsonpath.New("id")),
					statecheck.ExpectKnownValue("pangolin_virtual_api_key.test", tfjsonpath.New("name"), knownvalue.StringExact(updatedName)),
					statecheck.ExpectKnownValue("pangolin_virtual_api_key.test", tfjsonpath.New("description"), knownvalue.StringExact(updatedDescription)),
					statecheck.ExpectKnownValue("pangolin_virtual_api_key.test", tfjsonpath.New("resource_ids"), knownvalue.ListSizeExact(1)),
					statecheck.CompareValuePairs("pangolin_virtual_api_key.test", tfjsonpath.New("resource_ids").AtSliceIndex(0), "pangolin_resource.test", tfjsonpath.New("id"), compare.ValuesSame()),
					statecheck.ExpectKnownValue("pangolin_virtual_api_key.test", tfjsonpath.New("emails"), knownvalue.ListSizeExact(1)),
					statecheck.ExpectKnownValue("pangolin_virtual_api_key.test", tfjsonpath.New("emails"), listContains(knownvalue.StringExact("team@example.com"))),
				},
			},
			// Regression for review finding #6: re-applying with the
			// description line removed must clear it end-to-end. This key
			// never sets valid_for_seconds, so expires_at stays null
			// throughout. The implicit post-apply plan check proves the
			// provider stopped echoing the stale description.
			{
				Config: testAccVirtualApiKeyConfigNoDescription(name, updatedName, subdomain),
				ConfigStateChecks: []statecheck.StateCheck{
					keyID.AddStateValue("pangolin_virtual_api_key.test", tfjsonpath.New("id")),
					statecheck.ExpectKnownValue("pangolin_virtual_api_key.test", tfjsonpath.New("name"), knownvalue.StringExact(updatedName)),
					statecheck.ExpectKnownValue("pangolin_virtual_api_key.test", tfjsonpath.New("description"), knownvalue.Null()),
				},
			},
			// Import testing: the id is the string key id, which the harness
			// picks up from state by default. GET /virtual-api-key/{id}
			// never returns the emails list, so an imported state cannot
			// carry emails and verify must skip it. The secret IS returned
			// by that single GET, so import reproduces it and
			// ImportStateVerify can compare it; ignoring secret would mask
			// nothing, so it is deliberately not in the ignore list.
			{
				ResourceName:            "pangolin_virtual_api_key.test",
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"emails"},
			},
		},
	})
}

// TestAccVirtualApiKey_Scoped covers the scoped example in
// examples/resources/pangolin_virtual_api_key/resource.tf: specific
// resource_ids and an expiry window filling in the computed expires_at.
func TestAccVirtualApiKey_Scoped(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("Acceptance tests skipped unless env 'TF_ACC' set")
	}

	// The key name and the parent resource identities embed a random token
	// so parallel runs never share them.
	rName := testRandToken()
	name := fmt.Sprintf("CI key %s", rName)
	subdomain := fmt.Sprintf("test-vak-scoped-%s", rName)

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.SkipBelow(tfversion.Version1_4_6),
		},
		CheckDestroy: testAccCheckGoneAfterDestroy("pangolin_virtual_api_key", testAccCheckVirtualApiKeyGone),
		Steps: []resource.TestStep{
			{
				Config: testAccVirtualApiKeyConfigScoped(name, subdomain),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("pangolin_virtual_api_key.test", tfjsonpath.New("name"), knownvalue.StringExact(name)),
					statecheck.ExpectKnownValue("pangolin_virtual_api_key.test", tfjsonpath.New("resource_ids"), knownvalue.ListSizeExact(1)),
					statecheck.CompareValuePairs("pangolin_virtual_api_key.test", tfjsonpath.New("resource_ids").AtSliceIndex(0), "pangolin_resource.test", tfjsonpath.New("id"), compare.ValuesSame()),
					// 30 days from now: expires_at is computed and set.
					statecheck.ExpectKnownValue("pangolin_virtual_api_key.test", tfjsonpath.New("expires_at"), knownvalue.NotNull()),
					statecheck.ExpectSensitiveValue("pangolin_virtual_api_key.test", tfjsonpath.New("secret")),
				},
			},
			// Regression for review finding #2: re-applying with
			// resource_ids = [] must apply cleanly and leave the list
			// empty. The running server rejects a zero-resource manual key
			// ("Select at least one public inference resource, or enable
			// all public inference resources"), so the same apply must
			// also set all_resources = true. A failure here is the
			// provider echoing the stale binding.
			{
				Config: testAccVirtualApiKeyConfigScopedCleared(name, subdomain),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("pangolin_virtual_api_key.test", tfjsonpath.New("name"), knownvalue.StringExact(name)),
					statecheck.ExpectKnownValue("pangolin_virtual_api_key.test", tfjsonpath.New("all_resources"), knownvalue.Bool(true)),
					statecheck.ExpectKnownValue("pangolin_virtual_api_key.test", tfjsonpath.New("resource_ids"), knownvalue.ListSizeExact(0)),
				},
			},
		},
	})
}

// TestAccVirtualApiKey_TooManyEmails proves the emails cap: 21 addresses must
// be rejected at validation time.
func TestAccVirtualApiKey_TooManyEmails(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("Acceptance tests skipped unless env 'TF_ACC' set")
	}

	rName := testRandToken()
	name := fmt.Sprintf("Over-cap key %s", rName)

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:      testAccVirtualApiKeyConfigEmails(name, 21),
				ExpectError: regexp.MustCompile(`(?i)(at most|no more than|maximum|exceed).{0,60}20`),
			},
		},
	})
}

// TestAccVirtualApiKey_AllResourcesWithIdsExpectError proves the scope
// exclusion: all_resources = true together with a non-empty resource_ids must
// be rejected at validation time, before the provider ever calls the API.
func TestAccVirtualApiKey_AllResourcesWithIdsExpectError(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("Acceptance tests skipped unless env 'TF_ACC' set")
	}

	rName := testRandToken()
	name := fmt.Sprintf("Conflicting scope key %s", rName)
	subdomain := fmt.Sprintf("test-vak-conflict-%s", rName)

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:      testAccVirtualApiKeyConfigAllResourcesWithIds(name, subdomain),
				ExpectError: regexp.MustCompile(`(?i)mutually exclusive`),
			},
		},
	})
}

// testAccVirtualApiKeyEmailList renders count distinct addresses as an HCL
// list body so the over-cap fixture needs no hand-counted literal.
func testAccVirtualApiKeyEmailList(count int) string {
	emails := make([]string, 0, count)
	for i := range count {
		emails = append(emails, fmt.Sprintf("user%02d@example.com", i))
	}

	quoted := make([]string, 0, count)
	for _, email := range emails {
		quoted = append(quoted, fmt.Sprintf("%q", email))
	}

	return strings.Join(quoted, ", ")
}

func testAccVirtualApiKeyConfig(name, description string) string {
	return fmt.Sprintf(`
provider "pangolin" {
	base_url = %[1]q
	token    = %[2]q
}

resource "pangolin_virtual_api_key" "test" {
	org_id       = %[3]q
	name         = %[4]q
	description  = %[5]q
	all_resources = true
}
`, testURL, testToken, testOrgID, name, description)
}

func testAccVirtualApiKeyConfigUpdated(name, updatedName, updatedDescription, subdomain string) string {
	return fmt.Sprintf(`
provider "pangolin" {
	base_url = %[1]q
	token    = %[2]q
}

resource "pangolin_resource" "test" {
	org_id      = %[3]q
	name        = "test-vak-app-%[4]s"
	mode        = "inference"
	subdomain   = %[7]q
	domain_id   = "local"
	enabled     = true
}

resource "pangolin_virtual_api_key" "test" {
	org_id        = %[3]q
	name          = %[5]q
	description   = %[6]q
	all_resources = false
	resource_ids  = [pangolin_resource.test.id]
	emails        = ["team@example.com"]
}
`, testURL, testToken, testOrgID, name, updatedName, updatedDescription, subdomain)
}

// testAccVirtualApiKeyConfigScoped covers the scoped example. The bound
// resource must be mode = "inference": the server rejects non-inference
// resources in a virtual key's resourceIds with 400 "One or more resources
// are invalid public inference resources for this organization"
// (assertManualKeyResourcesInOrg, upstream server/lib/virtualApiKey.ts:67-107).
func testAccVirtualApiKeyConfigScoped(name, subdomain string) string {
	return fmt.Sprintf(`
provider "pangolin" {
	base_url = %[1]q
	token    = %[2]q
}

resource "pangolin_resource" "test" {
	org_id    = %[3]q
	name      = "test-vak-scoped-app-%[4]s"
	mode      = "inference"
	subdomain = %[5]q
	domain_id = "local"
	enabled   = true
}

resource "pangolin_virtual_api_key" "test" {
	org_id            = %[3]q
	name              = %[6]q
	resource_ids      = [pangolin_resource.test.id]
	valid_for_seconds = 2592000
	emails            = ["team@example.com"]
}
`, testURL, testToken, testOrgID, name, subdomain, name)
}

// testAccVirtualApiKeyConfigNoDescription is the updated fixture with the
// description line removed: the correct target behaviour sends an explicit
// null on update so the server clears it rather than the provider keeping the
// stale text in state. The key never sets valid_for_seconds, so the computed
// expires_at stays null.
func testAccVirtualApiKeyConfigNoDescription(name, updatedName, subdomain string) string {
	return fmt.Sprintf(`
provider "pangolin" {
	base_url = %[1]q
	token    = %[2]q
}

resource "pangolin_resource" "test" {
	org_id    = %[3]q
	name      = "test-vak-app-%[4]s"
	mode      = "inference"
	subdomain = %[5]q
	domain_id = "local"
	enabled   = true
}

resource "pangolin_virtual_api_key" "test" {
	org_id        = %[3]q
	name          = %[6]q
	all_resources = false
	resource_ids  = [pangolin_resource.test.id]
	emails        = ["team@example.com"]
}
`, testURL, testToken, testOrgID, name, subdomain, updatedName)
}

// testAccVirtualApiKeyConfigScopedCleared re-applies the scoped fixture with
// resource_ids emptied and all_resources = true. The server forbids a
// zero-resource manual key: an update answers 400 "Select at least one public
// inference resource, or enable all public inference resources" unless the
// key keeps a non-empty resource list OR enables all public inference
// resources. That rule ships in the pinned tree: the create-time refine with
// the exact message is server/routers/virtualApiKey/validation.ts:54-61, and
// update enforcement is server/lib/virtualApiKey.ts:78-83
// (assertManualKeyResourcesInOrg, called from
// updateVirtualApiKey.ts:143-147). Clearing the list therefore requires
// flipping all_resources in the same apply. The bound inference resource
// stays configured; only the key's binding list changes.
func testAccVirtualApiKeyConfigScopedCleared(name, subdomain string) string {
	return fmt.Sprintf(`
provider "pangolin" {
	base_url = %[1]q
	token    = %[2]q
}

resource "pangolin_resource" "test" {
	org_id    = %[3]q
	name      = "test-vak-scoped-app-%[4]s"
	mode      = "inference"
	subdomain = %[5]q
	domain_id = "local"
	enabled   = true
}

resource "pangolin_virtual_api_key" "test" {
	org_id            = %[3]q
	name              = %[6]q
	all_resources     = true
	resource_ids      = []
	valid_for_seconds = 2592000
	emails            = ["team@example.com"]
}
`, testURL, testToken, testOrgID, name, subdomain, name)
}

// testAccVirtualApiKeyConfigAllResourcesWithIds configures the key with both
// scope attributes at once: all_resources = true and a non-empty
// resource_ids bound to an inference fixture, mirroring Scoped's resource.
// The provider's ValidateConfig must reject the pair as mutually exclusive.
func testAccVirtualApiKeyConfigAllResourcesWithIds(name, subdomain string) string {
	return fmt.Sprintf(`
provider "pangolin" {
	base_url = %[1]q
	token    = %[2]q
}

resource "pangolin_resource" "test" {
	org_id    = %[3]q
	name      = "test-vak-conflict-app-%[4]s"
	mode      = "inference"
	subdomain = %[5]q
	domain_id = "local"
	enabled   = true
}

resource "pangolin_virtual_api_key" "test" {
	org_id        = %[3]q
	name          = %[6]q
	all_resources = true
	resource_ids  = [pangolin_resource.test.id]
}
`, testURL, testToken, testOrgID, name, subdomain, name)
}

func testAccVirtualApiKeyConfigEmails(name string, emailCount int) string {
	return fmt.Sprintf(`
provider "pangolin" {
	base_url = %[1]q
	token    = %[2]q
}

resource "pangolin_virtual_api_key" "test" {
	org_id        = %[3]q
	name          = %[4]q
	all_resources = true
	emails        = [%[5]s]
}
`, testURL, testToken, testOrgID, name, testAccVirtualApiKeyEmailList(emailCount))
}

// testAccDeleteVirtualApiKeyOutOfBand issues the DELETE a non-Terraform actor
// would issue for the virtual API key held in state: its own string id.
func testAccDeleteVirtualApiKeyOutOfBand(ctx context.Context, id string, attributes map[string]string) error {
	return client.NewClient(testURL, testToken).DeleteVirtualApiKey(ctx, id)
}

// testAccVirtualApiKeyDisappearsChecks asserts the key's attributes for the
// basic config. The out-of-band delete is added only by the step that expects
// a non-empty plan afterwards.
func testAccVirtualApiKeyDisappearsChecks(name, description string) []statecheck.StateCheck {
	return []statecheck.StateCheck{
		statecheck.ExpectKnownValue("pangolin_virtual_api_key.test", tfjsonpath.New("name"), knownvalue.StringExact(name)),
		statecheck.ExpectKnownValue("pangolin_virtual_api_key.test", tfjsonpath.New("description"), knownvalue.StringExact(description)),
		statecheck.ExpectKnownValue("pangolin_virtual_api_key.test", tfjsonpath.New("all_resources"), knownvalue.Bool(true)),
		statecheck.ExpectKnownValue("pangolin_virtual_api_key.test", tfjsonpath.New("id"), knownvalue.NotNull()),
	}
}

// The out-of-band delete proves Read removes state and that CheckDestroy must
// tolerate a DELETE answering 404.
func TestAccVirtualApiKey_Disappears(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("Acceptance tests skipped unless env 'TF_ACC' set")
	}

	// The key name and description embed a random token so parallel runs
	// never share the fixture identity.
	rName := testRandToken()
	name := fmt.Sprintf("Disappears team key %s", rName)
	description := fmt.Sprintf("Disappears shared key %s", rName)

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				// Create and Read testing. The out-of-band delete in the state
				// checks makes this step's final plan non-empty: the key must be
				// recreated. Disappears scenario:
				// https://developer.hashicorp.com/terraform/plugin/testing/testing-patterns#disappears-scenario
				//
				// The name and description below must match
				// testAccVirtualApiKeyDisappearsChecks.
				//
				Config: testAccVirtualApiKeyConfig(name, description),
				ConfigStateChecks: append(testAccVirtualApiKeyDisappearsChecks(name, description),
					testAccDeleteOutOfBandStateCheck("pangolin_virtual_api_key", "pangolin_virtual_api_key.test", testAccDeleteVirtualApiKeyOutOfBand),
				),
				ExpectNonEmptyPlan: true,
			},
			{
				// Recreate the key the out-of-band delete removed, exercising
				// the Read not-found path.
				Config:            testAccVirtualApiKeyConfig(name, description),
				ConfigStateChecks: testAccVirtualApiKeyDisappearsChecks(name, description),
			},
		},
		// Destroy testing: the key must be verifiably absent from the API
		// afterwards, and a second DELETE answering 404 must not fail.
		CheckDestroy: testAccCheckGoneAfterDestroy("pangolin_virtual_api_key", testAccCheckVirtualApiKeyGone),
	})
}

// testAccCheckVirtualApiKeyGone asks the API for the virtual API key and
// returns nil only when the lookup answers not-found, proving destroy
// actually removed it.
func testAccCheckVirtualApiKeyGone(id string, attributes map[string]string) error {
	c := client.NewClient(testURL, testToken)
	if _, err := c.GetVirtualApiKey(context.Background(), id); err == nil {
		return fmt.Errorf("virtual API key %q still exists on the API", id)
	} else if !client.IsNotFound(err) {
		return err
	}

	return nil
}
