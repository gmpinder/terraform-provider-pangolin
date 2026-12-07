package provider

import (
	"fmt"
	"os"
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/compare"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
)

func TestAccAiProviderDataSource_Basic(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("Acceptance tests skipped unless env 'TF_ACC' set")
	}

	// The provider name embeds a random token so parallel runs never share
	// the fixture identity.
	rName := testRandToken()
	name := fmt.Sprintf("Data Source AI Provider %s", rName)
	apiKey := fmt.Sprintf("sk-datasource-%s", rName)

	// niceID carries the server-assigned nice_id from the created provider
	// into the data source lookup: the resource and the data source must
	// agree on the same nice_id, mirroring
	// examples/data-sources/pangolin_ai_provider/data-source.tf.
	niceID := statecheck.CompareValue(compare.ValuesSame())

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckGoneAfterDestroy("pangolin_ai_provider", testAccCheckAiProviderGone),
		Steps: []resource.TestStep{
			{
				Config: testAccAiProviderDataSourceConfig(name, apiKey),
				ConfigStateChecks: []statecheck.StateCheck{
					niceID.AddStateValue("pangolin_ai_provider.test", tfjsonpath.New("nice_id")),
					niceID.AddStateValue("data.pangolin_ai_provider.test", tfjsonpath.New("nice_id")),
					statecheck.ExpectKnownValue("data.pangolin_ai_provider.test", tfjsonpath.New("org_id"), knownvalue.StringExact(testOrgID)),
					// The lookup by org_id + nice_id must surface the same
					// provider: name and id match the created resource.
					statecheck.CompareValuePairs("data.pangolin_ai_provider.test", tfjsonpath.New("name"), "pangolin_ai_provider.test", tfjsonpath.New("name"), compare.ValuesSame()),
					statecheck.ExpectKnownValue("data.pangolin_ai_provider.test", tfjsonpath.New("name"), knownvalue.StringExact(name)),
					statecheck.CompareValuePairs("data.pangolin_ai_provider.test", tfjsonpath.New("id"), "pangolin_ai_provider.test", tfjsonpath.New("id"), compare.ValuesSame()),
					statecheck.ExpectKnownValue("data.pangolin_ai_provider.test", tfjsonpath.New("type"), knownvalue.StringExact("openai")),
					statecheck.ExpectKnownValue("data.pangolin_ai_provider.test", tfjsonpath.New("enabled"), knownvalue.Bool(true)),
				},
			},
			// A lookup by a nice_id no provider owns must fail with the
			// data source's not-found diagnostic rather than silently
			// returning an empty object. The loose pattern covers both the
			// data source summary and the API's own 404 wording.
			{
				Config:      testAccAiProviderDataSourceConfigMissing(rName),
				ExpectError: regexp.MustCompile(`(?i)not found.*`),
			},
		},
	})
}

// testAccAiProviderDataSourceConfigMissing reads an AI provider by a nice_id
// shaped like a server-assigned one but never created in the org.
func testAccAiProviderDataSourceConfigMissing(rName string) string {
	return fmt.Sprintf(`
provider "pangolin" {
	base_url = %[1]q
	token    = %[2]q
}

data "pangolin_ai_provider" "missing" {
	org_id  = %[3]q
	nice_id = "missing-%[4]s"
}
`, testURL, testToken, testOrgID, rName)
}

// testAccAiProviderDataSourceConfig creates an AI provider and reads it back
// through the data source by the provider's computed nice_id, the lookup
// documented in examples/data-sources/pangolin_ai_provider/data-source.tf.
func testAccAiProviderDataSourceConfig(name, apiKey string) string {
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

data "pangolin_ai_provider" "test" {
	org_id  = pangolin_ai_provider.test.org_id
	nice_id = pangolin_ai_provider.test.nice_id
}
`, testURL, testToken, testOrgID, name, apiKey)
}
