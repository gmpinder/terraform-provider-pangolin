package provider

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"testing"

	"github.com/gmpinder/terraform-provider-pangolin/internal/client"
	"github.com/hashicorp/terraform-plugin-testing/compare"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
)

func TestAccAiModel_Basic(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("Acceptance tests skipped unless env 'TF_ACC' set")
	}

	// The parent provider and model names embed a random token so parallel
	// runs never share the fixture identity.
	rName := testRandToken()
	providerName := fmt.Sprintf("Test Model Provider %s", rName)
	apiKey := fmt.Sprintf("sk-model-test-%s", rName)
	name := fmt.Sprintf("GPT-4o %s", rName)
	updatedName := fmt.Sprintf("Updated GPT-4o %s", rName)

	// modelID pins the id the API assigns at create time across every step
	// so a silent destroy+recreate cannot pass while the plan looks clean.
	modelID := statecheck.CompareValue(compare.ValuesSame())

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckGoneAfterDestroy("pangolin_ai_model", testAccCheckAiModelGone),
		Steps: []resource.TestStep{
			// Create and Read testing
			{
				Config: testAccAiModelConfig(providerName, apiKey, name),
				ConfigStateChecks: []statecheck.StateCheck{
					modelID.AddStateValue("pangolin_ai_model.test", tfjsonpath.New("id")),
					statecheck.ExpectKnownValue("pangolin_ai_model.test", tfjsonpath.New("model_key"), knownvalue.StringExact("gpt-4o")),
					statecheck.ExpectKnownValue("pangolin_ai_model.test", tfjsonpath.New("name"), knownvalue.StringExact(name)),
					statecheck.ExpectKnownValue("pangolin_ai_model.test", tfjsonpath.New("list_type"), knownvalue.StringExact("allow")),
					statecheck.ExpectKnownValue("pangolin_ai_model.test", tfjsonpath.New("id"), knownvalue.NotNull()),
					// provider_id resolves to the parent provider's id.
					statecheck.CompareValuePairs("pangolin_ai_model.test", tfjsonpath.New("provider_id"), "pangolin_ai_provider.test", tfjsonpath.New("id"), compare.ValuesSame()),
				},
			},
			// Update and Read testing: name, list_type, and enabled flip.
			{
				Config: testAccAiModelConfigUpdated(providerName, apiKey, updatedName),
				ConfigStateChecks: []statecheck.StateCheck{
					modelID.AddStateValue("pangolin_ai_model.test", tfjsonpath.New("id")),
					statecheck.ExpectKnownValue("pangolin_ai_model.test", tfjsonpath.New("name"), knownvalue.StringExact(updatedName)),
					statecheck.ExpectKnownValue("pangolin_ai_model.test", tfjsonpath.New("model_key"), knownvalue.StringExact("gpt-4o")),
					statecheck.ExpectKnownValue("pangolin_ai_model.test", tfjsonpath.New("list_type"), knownvalue.StringExact("block")),
					statecheck.ExpectKnownValue("pangolin_ai_model.test", tfjsonpath.New("enabled"), knownvalue.Bool(false)),
				},
			},
			// Regression for review finding #6: model_key is updatable, so a
			// new key must move the model in place (the pinned id holds) and
			// the post-apply plan must stay empty rather than echo the
			// stored key.
			{
				Config: testAccAiModelConfigModelKey(providerName, apiKey, updatedName),
				ConfigStateChecks: []statecheck.StateCheck{
					modelID.AddStateValue("pangolin_ai_model.test", tfjsonpath.New("id")),
					statecheck.ExpectKnownValue("pangolin_ai_model.test", tfjsonpath.New("model_key"), knownvalue.StringExact("gpt-4o-mini")),
					statecheck.ExpectKnownValue("pangolin_ai_model.test", tfjsonpath.New("name"), knownvalue.StringExact(updatedName)),
				},
			},
			// Import testing: the id is the numeric model id, so the default
			// import identifier from state suffices.
			{
				ResourceName:      "pangolin_ai_model.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

// testAccAiModelConfig mirrors the allow-list example in
// examples/resources/pangolin_ai_model/resource.tf.
func testAccAiModelConfig(providerName, apiKey, name string) string {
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
	enabled      = true
}

resource "pangolin_ai_model" "test" {
	provider_id = pangolin_ai_provider.test.id
	model_key   = "gpt-4o"
	name        = %[6]q
	list_type   = "allow"
}
`, testURL, testToken, testOrgID, providerName, apiKey, name)
}

// testAccAiModelConfigUpdated exercises the block-list example shape while
// mutating every mutable model attribute.
func testAccAiModelConfigUpdated(providerName, apiKey, name string) string {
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
	enabled      = true
}

resource "pangolin_ai_model" "test" {
	provider_id = pangolin_ai_provider.test.id
	model_key   = "gpt-4o"
	name        = %[6]q
	list_type   = "block"
	enabled     = false
}
`, testURL, testToken, testOrgID, providerName, apiKey, name)
}

// testAccAiModelConfigModelKey re-applies the updated fixture with a new
// model_key: the update must move the key in place instead of the provider
// resubmitting the stored one.
func testAccAiModelConfigModelKey(providerName, apiKey, name string) string {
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
	enabled      = true
}

resource "pangolin_ai_model" "test" {
	provider_id = pangolin_ai_provider.test.id
	model_key   = "gpt-4o-mini"
	name        = %[6]q
	list_type   = "block"
	enabled     = false
}
`, testURL, testToken, testOrgID, providerName, apiKey, name)
}

// testAccDeleteAiModelOutOfBand issues the DELETE a non-Terraform actor would
// issue for the AI model held in state: its own numeric id.
func testAccDeleteAiModelOutOfBand(ctx context.Context, id string, attributes map[string]string) error {
	own, err := strconv.ParseInt(id, 10, 64)
	if err != nil {
		return fmt.Errorf("AI model id %q is not an integer", id)
	}

	return client.NewClient(testURL, testToken).DeleteAiModel(ctx, int(own))
}

// testAccAiModelDisappearsChecks asserts the model's attributes. The
// out-of-band delete is added only by the step that expects a non-empty plan
// afterwards.
func testAccAiModelDisappearsChecks(name string) []statecheck.StateCheck {
	return []statecheck.StateCheck{
		statecheck.ExpectKnownValue("pangolin_ai_model.test", tfjsonpath.New("model_key"), knownvalue.StringExact("gpt-4o")),
		statecheck.ExpectKnownValue("pangolin_ai_model.test", tfjsonpath.New("name"), knownvalue.StringExact(name)),
		statecheck.ExpectKnownValue("pangolin_ai_model.test", tfjsonpath.New("list_type"), knownvalue.StringExact("allow")),
		statecheck.ExpectKnownValue("pangolin_ai_model.test", tfjsonpath.New("id"), knownvalue.NotNull()),
	}
}

// The out-of-band delete proves Read removes state and that CheckDestroy must
// tolerate a DELETE answering 404.
func TestAccAiModel_Disappears(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("Acceptance tests skipped unless env 'TF_ACC' set")
	}

	// The parent provider and model names embed a random token so parallel
	// runs never share the fixture identity.
	rName := testRandToken()
	providerName := fmt.Sprintf("Disappears Model Provider %s", rName)
	apiKey := fmt.Sprintf("sk-disappears-%s", rName)
	name := fmt.Sprintf("Disappears GPT-4o %s", rName)

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				// Create and Read testing. The out-of-band delete in the state
				// checks makes this step's final plan non-empty: the model must
				// be recreated. Disappears scenario:
				// https://developer.hashicorp.com/terraform/plugin/testing/testing-patterns#disappears-scenario
				//
				// The name below must match testAccAiModelDisappearsChecks.
				//
				Config: testAccAiModelConfig(providerName, apiKey, name),
				ConfigStateChecks: append(testAccAiModelDisappearsChecks(name),
					testAccDeleteOutOfBandStateCheck("pangolin_ai_model", "pangolin_ai_model.test", testAccDeleteAiModelOutOfBand),
				),
				ExpectNonEmptyPlan: true,
			},
			{
				// Recreate the model the out-of-band delete removed, exercising
				// the Read not-found path.
				Config:            testAccAiModelConfig(providerName, apiKey, name),
				ConfigStateChecks: testAccAiModelDisappearsChecks(name),
			},
		},
		// Destroy testing: the model must be verifiably absent from the API
		// afterwards, and a second DELETE answering 404 must not fail.
		CheckDestroy: testAccCheckGoneAfterDestroy("pangolin_ai_model", testAccCheckAiModelGone),
	})
}

// testAccCheckAiModelGone asks the API for the AI model and returns nil only
// when the lookup answers not-found, proving destroy actually removed it.
func testAccCheckAiModelGone(id string, attributes map[string]string) error {
	own, err := strconv.ParseInt(id, 10, 64)
	if err != nil {
		return fmt.Errorf("AI model id %q is not an integer", id)
	}

	c := client.NewClient(testURL, testToken)
	if _, err := c.GetAiModel(context.Background(), int(own)); err == nil {
		return fmt.Errorf("AI model %q still exists on the API", id)
	} else if !client.IsNotFound(err) {
		return err
	}

	return nil
}
