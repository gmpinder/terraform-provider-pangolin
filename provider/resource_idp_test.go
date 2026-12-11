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

func TestAccIDPOidc_Basic(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("Acceptance tests skipped unless env 'TF_ACC' set")
	}

	// The idp name and client credentials embed a random token so parallel
	// runs never share the fixture identity.
	rName := testRandToken()
	idpName := fmt.Sprintf("test-idp-%s", rName)
	clientID := fmt.Sprintf("test-client-id-%s", rName)
	clientSecret := fmt.Sprintf("test-client-secret-%s", rName)
	updatedName := fmt.Sprintf("test-idp-updated-%s", rName)

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccIDPOidcConfig(idpName, clientID, clientSecret),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("pangolin_idp.test", tfjsonpath.New("name"), knownvalue.StringExact(idpName)),
					statecheck.ExpectKnownValue("pangolin_idp.test", tfjsonpath.New("client_id"), knownvalue.StringExact(clientID)),
					statecheck.ExpectKnownValue("pangolin_idp.test", tfjsonpath.New("client_secret"), knownvalue.StringExact(clientSecret)),
					statecheck.ExpectKnownValue("pangolin_idp.test", tfjsonpath.New("id"), knownvalue.NotNull()),
				},
			},
			{
				Config: testAccIDPOidcConfigUpdated(updatedName, clientID, clientSecret),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("pangolin_idp.test", tfjsonpath.New("name"), knownvalue.StringExact(updatedName)),
					statecheck.ExpectKnownValue("pangolin_idp.test", tfjsonpath.New("scopes"), knownvalue.StringExact("openid profile email")),
				},
			},
		},
	})
}

func testAccIDPOidcConfig(name, clientID, clientSecret string) string {
	return fmt.Sprintf(`
provider "pangolin" {
    base_url = %[1]q
    token    = %[2]q
}

resource "pangolin_idp" "test" {
    name        = %[3]q
    client_id   = %[4]q
    client_secret = %[5]q
    auth_url    = "https://example.com/oauth2/auth"
    token_url   = "https://example.com/oauth2/token"
    identifier_path = "sub"
    scopes      = "openid"
}
`, testURL, testToken, name, clientID, clientSecret)
}

func testAccIDPOidcConfigUpdated(name, clientID, clientSecret string) string {
	return fmt.Sprintf(`
provider "pangolin" {
    base_url = %[1]q
    token    = %[2]q
}

resource "pangolin_idp" "test" {
    name        = %[3]q
    client_id   = %[4]q
    client_secret = %[5]q
    auth_url    = "https://example.com/oauth2/auth"
    token_url   = "https://example.com/oauth2/token"
    identifier_path = "sub"
    scopes      = "openid profile email"
}
`, testURL, testToken, name, clientID, clientSecret)
}

// testAccDeleteIdpOutOfBand issues the DELETE a non-Terraform actor would issue
// for the idp held in state: an idp's id is its own numeric id, so there is no
// parent to resolve.
func testAccDeleteIdpOutOfBand(ctx context.Context, id string, attributes map[string]string) error {
	own, err := strconv.ParseInt(id, 10, 64)
	if err != nil {
		return fmt.Errorf("idp id %q is not an integer", id)
	}

	return client.NewClient(testURL, testToken).DeleteOIDCIdP(ctx, own)
}

// testAccIDPOidcDisappearsChecks asserts the idp's attributes for the idp
// named name. The out-of-band delete is added only by the step that expects a
// non-empty plan afterwards.
func testAccIDPOidcDisappearsChecks(name, clientID, clientSecret string) []statecheck.StateCheck {
	return []statecheck.StateCheck{
		statecheck.ExpectKnownValue("pangolin_idp.test", tfjsonpath.New("name"), knownvalue.StringExact(name)),
		statecheck.ExpectKnownValue("pangolin_idp.test", tfjsonpath.New("client_id"), knownvalue.StringExact(clientID)),
		statecheck.ExpectKnownValue("pangolin_idp.test", tfjsonpath.New("client_secret"), knownvalue.StringExact(clientSecret)),
		statecheck.ExpectKnownValue("pangolin_idp.test", tfjsonpath.New("id"), knownvalue.NotNull()),
	}
}

// The out-of-band delete proves Read removes state and that CheckDestroy must
// tolerate a DELETE answering 404.
func TestAccIDPOidc_Disappears(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("Acceptance tests skipped unless env 'TF_ACC' set")
	}

	// The idp name and client credentials embed a random token so parallel
	// runs never share the fixture identity.
	rName := testRandToken()
	idpName := fmt.Sprintf("test-idp-%s", rName)
	clientID := fmt.Sprintf("test-client-id-%s", rName)
	clientSecret := fmt.Sprintf("test-client-secret-%s", rName)

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				// Create and Read testing
				// The out-of-band delete in the state checks makes this step's
				// final plan non-empty: the idp must be recreated. Disappears
				// scenario: https://developer.hashicorp.com/terraform/plugin/testing/testing-patterns#disappears-scenario
				Config: testAccIDPOidcConfig(idpName, clientID, clientSecret),
				ConfigStateChecks: append(testAccIDPOidcDisappearsChecks(idpName, clientID, clientSecret),
					testAccDeleteOutOfBandStateCheck("pangolin_idp", "pangolin_idp.test", testAccDeleteIdpOutOfBand),
				),
				ExpectNonEmptyPlan: true,
			},
			{
				// Recreate the idp the out-of-band delete removed.
				Config:            testAccIDPOidcConfig(idpName, clientID, clientSecret),
				ConfigStateChecks: testAccIDPOidcDisappearsChecks(idpName, clientID, clientSecret),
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
	if _, err := c.GetIdP(context.Background(), own); err == nil {
		return fmt.Errorf("idp %q still exists on the API", id)
	} else if !client.IsNotFound(err) {
		return err
	}

	return nil
}
