package provider

import (
	"fmt"
	"os"
	"strconv"
	"testing"

	"github.com/gmpinder/terraform-provider-pangolin/internal/client"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccIDPOidc_Basic(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("Acceptance tests skipped unless env 'TF_ACC' set")
	}

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccIDPOidcConfig(),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("pangolin_idp.test", "name", "test-idp"),
					resource.TestCheckResourceAttr("pangolin_idp.test", "client_id", "test-client-id"),
					resource.TestCheckResourceAttr("pangolin_idp.test", "client_secret", "test-client-secret"),
					resource.TestCheckResourceAttrSet("pangolin_idp.test", "id"),
				),
			},
			{
				Config: testAccIDPOidcConfigUpdated(),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("pangolin_idp.test", "name", "test-idp-updated"),
					resource.TestCheckResourceAttr("pangolin_idp.test", "scopes", "openid profile email"),
				),
			},
		},
	})
}

func testAccIDPOidcConfig() string {
	return fmt.Sprintf(`
provider "pangolin" {
    base_url = %[1]q
    token    = %[2]q
}

resource "pangolin_idp" "test" {
    name        = "test-idp"
    client_id   = "test-client-id"
    client_secret = "test-client-secret"
    auth_url    = "https://example.com/oauth2/auth"
    token_url   = "https://example.com/oauth2/token"
    identifier_path = "sub"
    scopes      = "openid"
}
`, testURL, testToken)
}

func testAccIDPOidcConfigUpdated() string {
	return fmt.Sprintf(`
provider "pangolin" {
    base_url = %[1]q
    token    = %[2]q
}

resource "pangolin_idp" "test" {
    name        = "test-idp-updated"
    client_id   = "test-client-id"
    client_secret = "test-client-secret"
    auth_url    = "https://example.com/oauth2/auth"
    token_url   = "https://example.com/oauth2/token"
    identifier_path = "sub"
    scopes      = "openid profile email"
}
`, testURL, testToken)
}

// testAccDeleteIdpOutOfBand issues the DELETE a non-Terraform actor would issue
// for the idp held in state: an idp's id is its own numeric id, so there is no
// parent to resolve.
func testAccDeleteIdpOutOfBand(id string, attributes map[string]string) error {
	own, err := strconv.ParseInt(id, 10, 64)
	if err != nil {
		return fmt.Errorf("idp id %q is not an integer", id)
	}

	return client.NewClient(testURL, testToken).DeleteOIDCIdP(own)
}

// testAccIDPOidcDisappearsChecks asserts the idp's attributes. The out-of-band
// delete is added only by the step that expects a non-empty plan afterwards.
func testAccIDPOidcDisappearsChecks() resource.TestCheckFunc {
	return resource.ComposeAggregateTestCheckFunc(
		resource.TestCheckResourceAttr("pangolin_idp.test", "name", "test-idp"),
		resource.TestCheckResourceAttr("pangolin_idp.test", "client_id", "test-client-id"),
		resource.TestCheckResourceAttr("pangolin_idp.test", "client_secret", "test-client-secret"),
		resource.TestCheckResourceAttrSet("pangolin_idp.test", "id"),
	)
}

// The out-of-band delete proves Read removes state and that CheckDestroy must
// tolerate a DELETE answering 404.
func TestAccIDPOidc_Disappears(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("Acceptance tests skipped unless env 'TF_ACC' set")
	}

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				// Create and Read testing
				// The out-of-band delete during Check makes this step's final
				// plan non-empty: the idp must be recreated. Disappears
				// scenario: https://developer.hashicorp.com/terraform/plugin/testing/testing-patterns#disappears-scenario
				Config: testAccIDPOidcConfig(),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccIDPOidcDisappearsChecks(),
					testAccDeleteOutOfBand("pangolin_idp", "pangolin_idp.test", testAccDeleteIdpOutOfBand),
				),
				ExpectNonEmptyPlan: true,
			},
			{
				// Recreate the idp the out-of-band delete removed.
				Config: testAccIDPOidcConfig(),
				Check:  testAccIDPOidcDisappearsChecks(),
			},
		},
		// Destroy testing: the idp must be verifiably absent from the API
		// afterwards, and a second DELETE answering 404 must not fail.
		CheckDestroy: testAccCheckGoneAfterDestroy("pangolin_idp", testAccCheckIdpGone),
	})
}

// testAccCheckIdpGone asks the API for the idp and returns nil only when the
// lookup answers not-found, proving destroy actually removed it.
func testAccCheckIdpGone(id string, attributes map[string]string) error {
	own, err := strconv.ParseInt(id, 10, 64)
	if err != nil {
		return fmt.Errorf("idp id %q is not an integer", id)
	}

	c := client.NewClient(testURL, testToken)
	if _, err := c.GetIdP(own); err == nil {
		return fmt.Errorf("idp %q still exists on the API", id)
	} else if !client.IsNotFound(err) {
		return err
	}

	return nil
}
