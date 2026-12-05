package provider

import (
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

func TestAccSiteResource_Basic(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("Acceptance tests skipped unless env 'TF_ACC' set")
	}

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccSiteResourceConfig("test-app", "host", "app.internal", "app.test-tf.localhost"),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("pangolin_site_resource.test", tfjsonpath.New("name"), knownvalue.StringExact("test-app")),
					statecheck.ExpectKnownValue("pangolin_site_resource.test", tfjsonpath.New("mode"), knownvalue.StringExact("host")),
					statecheck.ExpectKnownValue("pangolin_site_resource.test", tfjsonpath.New("destination"), knownvalue.StringExact("app.internal")),
					statecheck.ExpectKnownValue("pangolin_site_resource.test", tfjsonpath.New("alias"), knownvalue.StringExact("app.test-tf.localhost")),
					statecheck.ExpectKnownValue("pangolin_site_resource.test", tfjsonpath.New("id"), knownvalue.NotNull()),
				},
			},
			{
				Config: testAccSiteResourceConfig("updated-app", "cidr", "10.0.0.0/24", "updated.test-tf.localhost"),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("pangolin_site_resource.test", tfjsonpath.New("name"), knownvalue.StringExact("updated-app")),
					statecheck.ExpectKnownValue("pangolin_site_resource.test", tfjsonpath.New("mode"), knownvalue.StringExact("cidr")),
					statecheck.ExpectKnownValue("pangolin_site_resource.test", tfjsonpath.New("destination"), knownvalue.StringExact("10.0.0.0/24")),
				},
			},
		},
	})
}

func testAccSiteResourceConfig(name, mode, destination, alias string) string {
	return fmt.Sprintf(`
provider "pangolin" {
  base_url = %[1]q
  token    = %[2]q
}

resource "pangolin_site" "test" {
	name = "test"
	org_id = %[3]q
}

resource "pangolin_site_resource" "test" {
  org_id      = %[3]q
  site_ids    = [pangolin_site.test.id]
  name        = %[4]q
  mode        = %[5]q
  destination = %[6]q
  alias       = %[7]q
  enabled     = true
  user_ids    = []
  role_ids    = [1]
  client_ids  = []
  tcp_port_range_string = "*"
  udp_port_range_string = "*"
  disable_icmp          = false
}

resource "pangolin_site_resource" "test_1" {
  org_id      = %[3]q
  site_ids    = [pangolin_site.test.id]
  name        = %[4]q
  mode        = %[5]q
  destination = %[6]q
  alias       = "other-test.localhost"
}
`, testURL, testToken, testOrgID, name, mode, destination, alias)
}

// testAccDeleteSiteResourceOutOfBand issues the DELETE a non-Terraform actor
// would issue for the site resource held in state: its own numeric id.
func testAccDeleteSiteResourceOutOfBand(id string, attributes map[string]string) error {
	own, err := strconv.ParseInt(id, 10, 64)
	if err != nil {
		return fmt.Errorf("site resource id %q is not an integer", id)
	}

	return client.NewClient(testURL, testToken).DeleteSiteResource(own)
}

// testAccSiteResourceDisappearsChecks asserts the site resource's attributes.
// The out-of-band delete is added only by the step that expects a non-empty
// plan afterwards.
func testAccSiteResourceDisappearsChecks() []statecheck.StateCheck {
	return []statecheck.StateCheck{
		statecheck.ExpectKnownValue("pangolin_site_resource.test", tfjsonpath.New("name"), knownvalue.StringExact("test-app-gone")),
		statecheck.ExpectKnownValue("pangolin_site_resource.test", tfjsonpath.New("mode"), knownvalue.StringExact("host")),
		statecheck.ExpectKnownValue("pangolin_site_resource.test", tfjsonpath.New("destination"), knownvalue.StringExact("app.internal")),
		statecheck.ExpectKnownValue("pangolin_site_resource.test", tfjsonpath.New("alias"), knownvalue.StringExact("gone.test-tf.localhost")),
		statecheck.ExpectKnownValue("pangolin_site_resource.test", tfjsonpath.New("id"), knownvalue.NotNull()),
	}
}

// The out-of-band delete proves Read removes state and that CheckDestroy must
// tolerate a DELETE answering 404.
func TestAccSiteResource_Disappears(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("Acceptance tests skipped unless env 'TF_ACC' set")
	}

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				// Create and Read testing
				// The out-of-band delete in the state checks makes this step's
				// final plan non-empty: the site resource must be recreated.
				// Disappears scenario:
				// https://developer.hashicorp.com/terraform/plugin/testing/testing-patterns#disappears-scenario
				Config: testAccSiteResourceConfigDisappears(),
				ConfigStateChecks: append(testAccSiteResourceDisappearsChecks(),
					testAccDeleteOutOfBandStateCheck("pangolin_site_resource", "pangolin_site_resource.test", testAccDeleteSiteResourceOutOfBand),
				),
				ExpectNonEmptyPlan: true,
			},
			{
				// Recreate the site resource the out-of-band delete removed.
				Config:            testAccSiteResourceConfigDisappears(),
				ConfigStateChecks: testAccSiteResourceDisappearsChecks(),
			},
		},
		// Destroy testing: the site resource must be verifiably absent from the API
		// afterwards, and a second DELETE answering 404 must not fail.
		CheckDestroy: testAccCheckGoneAfterDestroy("pangolin_site_resource", testAccCheckSiteResourceGone),
	})
}

func testAccSiteResourceConfigDisappears() string {
	return fmt.Sprintf(`
provider "pangolin" {
    base_url = %[1]q
    token    = %[2]q
}

resource "pangolin_site" "test" {
    name    = "test"
    org_id  = %[3]q
}

resource "pangolin_site_resource" "test" {
    org_id      = %[3]q
    site_ids    = [pangolin_site.test.id]
    name        = "test-app-gone"
    mode        = "host"
    destination = "app.internal"
    alias       = "gone.test-tf.localhost"
    enabled     = true
    user_ids    = []
    role_ids    = [1]
    client_ids  = []
    tcp_port_range_string = "*"
    udp_port_range_string = "*"
    disable_icmp          = false
}
`, testURL, testToken, testOrgID)
}

// testAccCheckSiteResourceGone asks the API for the site resource and returns nil
// only when the lookup answers not-found, proving destroy actually removed it.
func testAccCheckSiteResourceGone(id string, attributes map[string]string) error {
	own, err := strconv.ParseInt(id, 10, 64)
	if err != nil {
		return fmt.Errorf("site resource id %q is not an integer", id)
	}

	c := client.NewClient(testURL, testToken)
	if _, err := c.GetSiteResource(attributes["org_id"], own); err == nil {
		return fmt.Errorf("site resource %q still exists on the API", id)
	} else if !client.IsNotFound(err) {
		return err
	}

	return nil
}
