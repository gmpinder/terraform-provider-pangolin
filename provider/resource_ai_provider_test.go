package provider

import (
	"context"
	"fmt"
	"os"
	"regexp"
	"strconv"
	"testing"

	"github.com/gmpinder/terraform-provider-pangolin/internal/client"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
	"github.com/hashicorp/terraform-plugin-testing/tfversion"
)

func TestAccAiProvider_Basic(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("Acceptance tests skipped unless env 'TF_ACC' set")
	}

	// The provider name and API keys embed a random token so parallel runs
	// never share the fixture identity.
	rName := testRandToken()
	name := fmt.Sprintf("Test AI Provider %s", rName)
	updatedName := fmt.Sprintf("Updated AI Provider %s", rName)
	apiKey := fmt.Sprintf("sk-test-%s", rName)
	rotatedKey := fmt.Sprintf("sk-rotated-%s", rName)

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		// ExpectSensitiveValue needs terraform show -json to report the
		// sensitive flag, which 1.4.6 fixed.
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.SkipBelow(tfversion.Version1_4_6),
		},
		CheckDestroy: testAccCheckGoneAfterDestroy("pangolin_ai_provider", testAccCheckAiProviderGone),
		Steps: []resource.TestStep{
			// Create and Read testing
			{
				Config:            testAccAiProviderConfig(name, apiKey),
				ConfigStateChecks: testAccAiProviderChecks(name, 2),
			},
			// Update and Read testing: name, capabilities, enabled,
			// skip_tls_verification, headers, and an api_key rotation. The
			// type stays put; the next step covers its replacement rule.
			{
				Config: testAccAiProviderConfigUpdated(updatedName, rotatedKey),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("pangolin_ai_provider.test", tfjsonpath.New("name"), knownvalue.StringExact(updatedName)),
					statecheck.ExpectKnownValue("pangolin_ai_provider.test", tfjsonpath.New("type"), knownvalue.StringExact("openai")),
					statecheck.ExpectKnownValue("pangolin_ai_provider.test", tfjsonpath.New("enabled"), knownvalue.Bool(false)),
					statecheck.ExpectKnownValue("pangolin_ai_provider.test", tfjsonpath.New("skip_tls_verification"), knownvalue.Bool(true)),
					statecheck.ExpectKnownValue("pangolin_ai_provider.test", tfjsonpath.New("capabilities"), knownvalue.ListSizeExact(1)),
					statecheck.ExpectKnownValue("pangolin_ai_provider.test", tfjsonpath.New("capabilities"), listContains(knownvalue.StringExact("openai_responses"))),
					statecheck.ExpectKnownValue("pangolin_ai_provider.test", tfjsonpath.New("headers"), knownvalue.ListSizeExact(1)),
					statecheck.ExpectKnownValue("pangolin_ai_provider.test", tfjsonpath.New("headers"), listContains(knownvalue.ObjectPartial(map[string]knownvalue.Check{
						"name":  knownvalue.StringExact("X-Tenant"),
						"value": knownvalue.StringExact("updated"),
					}))),
					statecheck.ExpectKnownValue("pangolin_ai_provider.test", tfjsonpath.New("api_key_last_chars"), knownvalue.NotNull()),
					// The rotated key is a new secret, so assert the
					// attribute is still sensitive rather than its text.
					statecheck.ExpectSensitiveValue("pangolin_ai_provider.test", tfjsonpath.New("api_key")),
				},
			},
			// Changing type must plan a replacement, per the signed-off
			// schema contract. The PreApply check asserts the replace; the
			// step then applies it, and the state checks below confirm the
			// recreated custom-type provider is in a usable state.
			{
				Config: testAccAiProviderConfigChangedType(name),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("pangolin_ai_provider.test", plancheck.ResourceActionReplace),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("pangolin_ai_provider.test", tfjsonpath.New("org_id"), knownvalue.StringExact(testOrgID)),
					statecheck.ExpectKnownValue("pangolin_ai_provider.test", tfjsonpath.New("name"), knownvalue.StringExact(name)),
					statecheck.ExpectKnownValue("pangolin_ai_provider.test", tfjsonpath.New("type"), knownvalue.StringExact("custom")),
					statecheck.ExpectKnownValue("pangolin_ai_provider.test", tfjsonpath.New("upstream_url"), knownvalue.StringExact("https://example.com/v1")),
					statecheck.ExpectKnownValue("pangolin_ai_provider.test", tfjsonpath.New("auth_type"), knownvalue.StringExact("bearer")),
					statecheck.ExpectKnownValue("pangolin_ai_provider.test", tfjsonpath.New("enabled"), knownvalue.Bool(true)),
					statecheck.ExpectKnownValue("pangolin_ai_provider.test", tfjsonpath.New("id"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue("pangolin_ai_provider.test", tfjsonpath.New("nice_id"), knownvalue.StringRegexp(regexp.MustCompile(`^[a-zA-Z0-9-]+$`))),
					statecheck.ExpectKnownValue("pangolin_ai_provider.test", tfjsonpath.New("api_key_last_chars"), knownvalue.NotNull()),
					statecheck.ExpectSensitiveValue("pangolin_ai_provider.test", tfjsonpath.New("api_key")),
				},
			},
			// Import testing: the id is the numeric provider id, so the
			// default import identifier from state suffices.
			{
				ResourceName:      "pangolin_ai_provider.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

// testAccAiProviderChecks asserts the attributes common to every
// pangolin_ai_provider step for the basic config: the example's
// openai_chat/v1_models capabilities and a two-element capability list.
func testAccAiProviderChecks(name string, capabilityCount int) []statecheck.StateCheck {
	return []statecheck.StateCheck{
		statecheck.ExpectKnownValue("pangolin_ai_provider.test", tfjsonpath.New("org_id"), knownvalue.StringExact(testOrgID)),
		statecheck.ExpectKnownValue("pangolin_ai_provider.test", tfjsonpath.New("name"), knownvalue.StringExact(name)),
		statecheck.ExpectKnownValue("pangolin_ai_provider.test", tfjsonpath.New("type"), knownvalue.StringExact("openai")),
		statecheck.ExpectKnownValue("pangolin_ai_provider.test", tfjsonpath.New("enabled"), knownvalue.Bool(true)),
		statecheck.ExpectKnownValue("pangolin_ai_provider.test", tfjsonpath.New("capabilities"), knownvalue.ListSizeExact(capabilityCount)),
		statecheck.ExpectKnownValue("pangolin_ai_provider.test", tfjsonpath.New("capabilities"), listContains(
			knownvalue.StringExact("openai_chat"),
			knownvalue.StringExact("v1_models"),
		)),
		statecheck.ExpectKnownValue("pangolin_ai_provider.test", tfjsonpath.New("id"), knownvalue.NotNull()),
		// nice_id is server-assigned and matches ^[a-zA-Z0-9-]+$ with the
		// quantifier itself proving non-emptiness.
		statecheck.ExpectKnownValue("pangolin_ai_provider.test", tfjsonpath.New("nice_id"), knownvalue.StringRegexp(regexp.MustCompile(`^[a-zA-Z0-9-]+$`))),
		statecheck.ExpectKnownValue("pangolin_ai_provider.test", tfjsonpath.New("api_key_last_chars"), knownvalue.NotNull()),
		statecheck.ExpectSensitiveValue("pangolin_ai_provider.test", tfjsonpath.New("api_key")),
	}
}

func testAccAiProviderConfig(name, apiKey string) string {
	return fmt.Sprintf(`
provider "pangolin" {
	base_url = %[1]q
	token    = %[2]q
}

resource "pangolin_ai_provider" "test" {
	org_id       = %[3]q
	name         = %[4]q
	type         = "openai"
	api_key      = %[5]q
	upstream_url = "https://api.openai.com/v1"
	capabilities = ["openai_chat", "v1_models"]
	headers = [
		{
			name  = "X-Tenant"
			value = "acme"
		}
	]
	enabled = true
}
`, testURL, testToken, testOrgID, name, apiKey)
}

func testAccAiProviderConfigUpdated(updatedName, rotatedKey string) string {
	return fmt.Sprintf(`
provider "pangolin" {
	base_url = %[1]q
	token    = %[2]q
}

resource "pangolin_ai_provider" "test" {
	org_id                  = %[3]q
	name                    = %[4]q
	type                    = "openai"
	api_key                 = %[5]q
	upstream_url            = "https://api.openai.com/v1"
	capabilities            = ["openai_responses"]
	headers = [
		{
			name  = "X-Tenant"
			value = "updated"
		}
	]
	skip_tls_verification = true
	enabled               = false
}
`, testURL, testToken, testOrgID, updatedName, rotatedKey)
}

// testAccAiProviderConfigChangedType mirrors the custom example in
// examples/resources/pangolin_ai_provider/resource.tf so the type flip on the
// applied openai fixture plans a replacement.
func testAccAiProviderConfigChangedType(name string) string {
	return fmt.Sprintf(`
provider "pangolin" {
	base_url = %[1]q
	token    = %[2]q
}

resource "pangolin_ai_provider" "test" {
	org_id       = %[3]q
	name         = %[4]q
	type         = "custom"
	upstream_url = "https://example.com/v1"
	auth_type    = "bearer"
	api_key      = "cluster-key"
	capabilities = ["openai_chat"]
	enabled      = true
}
`, testURL, testToken, testOrgID, name)
}

// TestAccAiProvider_ApiKeyRemoval is the regression for review finding #1:
// re-applying the created provider's config with the api_key line removed
// must apply cleanly. A provider that echoes the stored key back to the API
// leaves a stale value behind and the step's implicit post-apply plan check
// fails on the resulting drift.
func TestAccAiProvider_ApiKeyRemoval(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("Acceptance tests skipped unless env 'TF_ACC' set")
	}

	// The provider name embeds a random token so parallel runs never share
	// the fixture identity.
	rName := testRandToken()
	name := fmt.Sprintf("Key Removal AI Provider %s", rName)
	apiKey := fmt.Sprintf("sk-removal-%s", rName)

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		// The shared checks include ExpectSensitiveValue, which needs
		// terraform show -json to report the sensitive flag.
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.SkipBelow(tfversion.Version1_4_6),
		},
		CheckDestroy: testAccCheckGoneAfterDestroy("pangolin_ai_provider", testAccCheckAiProviderGone),
		Steps: []resource.TestStep{
			{
				// Create WITH api_key: the shared checks assert the
				// sensitive flag on api_key.
				Config:            testAccAiProviderConfig(name, apiKey),
				ConfigStateChecks: testAccAiProviderChecks(name, 2),
			},
			{
				// Re-apply the identical config with the api_key line
				// removed. The implicit post-apply plan check is the
				// assertion: it passes only if the provider stops
				// echoing the stale key to the API, and the state check
				// confirms the attribute itself went null.
				Config: testAccAiProviderConfigNoAPIKey(name),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("pangolin_ai_provider.test", tfjsonpath.New("name"), knownvalue.StringExact(name)),
					statecheck.ExpectKnownValue("pangolin_ai_provider.test", tfjsonpath.New("api_key"), knownvalue.Null()),
				},
			},
		},
	})
}

// TestAccAiProvider_HeadersCleared is the regression for review finding #3:
// changing headers from one entry to an empty list must apply cleanly. The
// provider must send the emptied list on update rather than echo the stale
// header, or the post-apply plan keeps a diff.
func TestAccAiProvider_HeadersCleared(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("Acceptance tests skipped unless env 'TF_ACC' set")
	}

	// The provider name embeds a random token so parallel runs never share
	// the fixture identity.
	rName := testRandToken()
	name := fmt.Sprintf("Headers Cleared AI Provider %s", rName)
	apiKey := fmt.Sprintf("sk-headers-%s", rName)

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.SkipBelow(tfversion.Version1_4_6),
		},
		CheckDestroy: testAccCheckGoneAfterDestroy("pangolin_ai_provider", testAccCheckAiProviderGone),
		Steps: []resource.TestStep{
			{
				// Create with a single header entry.
				Config: testAccAiProviderConfig(name, apiKey),
				ConfigStateChecks: append(testAccAiProviderChecks(name, 2),
					statecheck.ExpectKnownValue("pangolin_ai_provider.test", tfjsonpath.New("headers"), knownvalue.ListSizeExact(1)),
				),
			},
			{
				// headers = []: the empty list must survive apply
				// untouched, so the step's implicit post-apply plan check
				// passes only when the stale entry is not echoed back.
				Config: testAccAiProviderConfigHeadersCleared(name, apiKey),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("pangolin_ai_provider.test", tfjsonpath.New("name"), knownvalue.StringExact(name)),
					statecheck.ExpectKnownValue("pangolin_ai_provider.test", tfjsonpath.New("headers"), knownvalue.ListSizeExact(0)),
				},
			},
		},
	})
}

// testAccAiProviderConfigNoAPIKey is the basic fixture with the api_key line
// removed: the correct target behaviour sends no key on update instead of
// resubmitting the stored one.
func testAccAiProviderConfigNoAPIKey(name string) string {
	return fmt.Sprintf(`
provider "pangolin" {
	base_url = %[1]q
	token    = %[2]q
}

resource "pangolin_ai_provider" "test" {
	org_id       = %[3]q
	name         = %[4]q
	type         = "openai"
	upstream_url = "https://api.openai.com/v1"
	capabilities = ["openai_chat", "v1_models"]
	headers = [
		{
			name  = "X-Tenant"
			value = "acme"
		}
	]
	enabled = true
}
`, testURL, testToken, testOrgID, name)
}

// testAccAiProviderConfigHeadersCleared is the basic fixture with the header
// list emptied; the known-type upstream_url and capabilities rules of the
// openai example still hold.
func testAccAiProviderConfigHeadersCleared(name, apiKey string) string {
	return fmt.Sprintf(`
provider "pangolin" {
	base_url = %[1]q
	token    = %[2]q
}

resource "pangolin_ai_provider" "test" {
	org_id       = %[3]q
	name         = %[4]q
	type         = "openai"
	api_key      = %[5]q
	upstream_url = "https://api.openai.com/v1"
	capabilities = ["openai_chat", "v1_models"]
	headers      = []
	enabled      = true
}
`, testURL, testToken, testOrgID, name, apiKey)
}

// testAccDeleteAiProviderOutOfBand issues the DELETE a non-Terraform actor
// would issue for the AI provider held in state: its own numeric id.
func testAccDeleteAiProviderOutOfBand(ctx context.Context, id string, attributes map[string]string) error {
	own, err := strconv.ParseInt(id, 10, 64)
	if err != nil {
		return fmt.Errorf("AI provider id %q is not an integer", id)
	}

	return client.NewClient(testURL, testToken).DeleteAiProvider(ctx, int(own))
}

// The out-of-band delete proves Read removes state and that CheckDestroy must
// tolerate a DELETE answering 404.
func TestAccAiProvider_Disappears(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("Acceptance tests skipped unless env 'TF_ACC' set")
	}

	// The provider name embeds a random token so parallel runs never share
	// the fixture identity.
	rName := testRandToken()
	name := fmt.Sprintf("Disappears AI Provider %s", rName)
	apiKey := fmt.Sprintf("sk-test-%s", rName)

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		// The shared checks include ExpectSensitiveValue, which needs
		// terraform show -json to report the sensitive flag.
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.SkipBelow(tfversion.Version1_4_6),
		},
		Steps: []resource.TestStep{
			{
				// Create and Read testing. The out-of-band delete in the state
				// checks makes this step's final plan non-empty: the provider
				// must be recreated. Disappears scenario:
				// https://developer.hashicorp.com/terraform/plugin/testing/testing-patterns#disappears-scenario
				//
				// The name below must match testAccAiProviderChecks in the
				// recreate step.
				Config: testAccAiProviderConfig(name, apiKey),
				ConfigStateChecks: append(testAccAiProviderChecks(name, 2),
					testAccDeleteOutOfBandStateCheck("pangolin_ai_provider", "pangolin_ai_provider.test", testAccDeleteAiProviderOutOfBand),
				),
				ExpectNonEmptyPlan: true,
			},
			{
				// Recreate the provider the out-of-band delete removed,
				// exercising the Read not-found path.
				Config:            testAccAiProviderConfig(name, apiKey),
				ConfigStateChecks: testAccAiProviderChecks(name, 2),
			},
		},
		// Destroy testing: the provider must be verifiably absent from the
		// API afterwards, and a second DELETE answering 404 must not fail.
		CheckDestroy: testAccCheckGoneAfterDestroy("pangolin_ai_provider", testAccCheckAiProviderGone),
	})
}

// testAccCheckAiProviderGone asks the API for the AI provider and returns nil
// only when the lookup answers not-found, proving destroy actually removed it.
func testAccCheckAiProviderGone(id string, attributes map[string]string) error {
	own, err := strconv.ParseInt(id, 10, 64)
	if err != nil {
		return fmt.Errorf("AI provider id %q is not an integer", id)
	}

	c := client.NewClient(testURL, testToken)
	if _, err := c.GetAiProvider(context.Background(), int(own)); err == nil {
		return fmt.Errorf("AI provider %q still exists on the API", id)
	} else if !client.IsNotFound(err) {
		return err
	}

	return nil
}
