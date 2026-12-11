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

func TestAccSiteResource_Basic(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("Acceptance tests skipped unless env 'TF_ACC' set")
	}

	// The fixture identities embed a random token so parallel runs never
	// share the site, names, destinations, or aliases.
	rName := testRandToken()
	siteName := fmt.Sprintf("test-%s", rName)
	name := fmt.Sprintf("test-app-%s", rName)
	destination := fmt.Sprintf("app-%s.internal", rName)
	alias := fmt.Sprintf("app-%s.test-tf.localhost", rName)
	otherAlias := fmt.Sprintf("other-%s.localhost", rName)
	updatedName := fmt.Sprintf("updated-app-%s", rName)
	updatedAlias := fmt.Sprintf("updated-%s.test-tf.localhost", rName)

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccSiteResourceConfig(siteName, otherAlias, name, "host", destination, alias),
				ConfigStateChecks: []statecheck.StateCheck{
					// The site's server-allocated subnet must be present, even
					// with concurrent tests allocating their own.
					statecheck.ExpectKnownValue("pangolin_site.test", tfjsonpath.New("address"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue("pangolin_site_resource.test", tfjsonpath.New("name"), knownvalue.StringExact(name)),
					statecheck.ExpectKnownValue("pangolin_site_resource.test", tfjsonpath.New("mode"), knownvalue.StringExact("host")),
					statecheck.ExpectKnownValue("pangolin_site_resource.test", tfjsonpath.New("destination"), knownvalue.StringExact(destination)),
					statecheck.ExpectKnownValue("pangolin_site_resource.test", tfjsonpath.New("alias"), knownvalue.StringExact(alias)),
					statecheck.ExpectKnownValue("pangolin_site_resource.test", tfjsonpath.New("id"), knownvalue.NotNull()),
				},
			},
			{
				Config: testAccSiteResourceConfig(siteName, otherAlias, updatedName, "cidr", "10.0.0.0/24", updatedAlias),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("pangolin_site_resource.test", tfjsonpath.New("name"), knownvalue.StringExact(updatedName)),
					statecheck.ExpectKnownValue("pangolin_site_resource.test", tfjsonpath.New("mode"), knownvalue.StringExact("cidr")),
					statecheck.ExpectKnownValue("pangolin_site_resource.test", tfjsonpath.New("destination"), knownvalue.StringExact("10.0.0.0/24")),
				},
			},
		},
	})
}

func testAccSiteResourceConfig(siteName, otherAlias, name, mode, destination, alias string) string {
	return fmt.Sprintf(`
provider "pangolin" {
  base_url = %[1]q
  token    = %[2]q
}

resource "pangolin_site" "test" {
	name = %[8]q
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
  alias       = %[9]q
}
`, testURL, testToken, testOrgID, name, mode, destination, alias, siteName, otherAlias)
}

// testAccDeleteSiteResourceOutOfBand issues the DELETE a non-Terraform actor
// would issue for the site resource held in state: its own numeric id.
func testAccDeleteSiteResourceOutOfBand(ctx context.Context, id string, attributes map[string]string) error {
	own, err := strconv.ParseInt(id, 10, 64)
	if err != nil {
		return fmt.Errorf("site resource id %q is not an integer", id)
	}

	return client.NewClient(testURL, testToken).DeleteSiteResource(ctx, own)
}

// testAccSiteResourceDisappearsChecks asserts the site resource's attributes
// for the resource named name. The out-of-band delete is added only by the
// step that expects a non-empty plan afterwards.
func testAccSiteResourceDisappearsChecks(name, destination, alias string) []statecheck.StateCheck {
	return []statecheck.StateCheck{
		statecheck.ExpectKnownValue("pangolin_site_resource.test", tfjsonpath.New("name"), knownvalue.StringExact(name)),
		statecheck.ExpectKnownValue("pangolin_site_resource.test", tfjsonpath.New("mode"), knownvalue.StringExact("host")),
		statecheck.ExpectKnownValue("pangolin_site_resource.test", tfjsonpath.New("destination"), knownvalue.StringExact(destination)),
		statecheck.ExpectKnownValue("pangolin_site_resource.test", tfjsonpath.New("alias"), knownvalue.StringExact(alias)),
		statecheck.ExpectKnownValue("pangolin_site_resource.test", tfjsonpath.New("id"), knownvalue.NotNull()),
	}
}

// The out-of-band delete proves Read removes state and that CheckDestroy must
// tolerate a DELETE answering 404.
func TestAccSiteResource_Disappears(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("Acceptance tests skipped unless env 'TF_ACC' set")
	}

	// The fixture identities embed a random token so parallel runs never
	// share the site, name, destination, or alias.
	rName := testRandToken()
	siteName := fmt.Sprintf("test-%s", rName)
	name := fmt.Sprintf("test-app-gone-%s", rName)
	destination := fmt.Sprintf("app-%s.internal", rName)
	alias := fmt.Sprintf("gone-%s.test-tf.localhost", rName)

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				// Create and Read testing
				// The out-of-band delete in the state checks makes this step's
				// final plan non-empty: the site resource must be recreated.
				// Disappears scenario:
				// https://developer.hashicorp.com/terraform/plugin/testing/testing-patterns#disappears-scenario
				Config: testAccSiteResourceConfigDisappears(siteName, name, destination, alias),
				ConfigStateChecks: append(testAccSiteResourceDisappearsChecks(name, destination, alias),
					testAccDeleteOutOfBandStateCheck("pangolin_site_resource", "pangolin_site_resource.test", testAccDeleteSiteResourceOutOfBand),
				),
				ExpectNonEmptyPlan: true,
			},
			{
				// Recreate the site resource the out-of-band delete removed.
				Config:            testAccSiteResourceConfigDisappears(siteName, name, destination, alias),
				ConfigStateChecks: testAccSiteResourceDisappearsChecks(name, destination, alias),
			},
		},
		// Destroy testing: the site resource must be verifiably absent from the API
		// afterwards, and a second DELETE answering 404 must not fail.
		CheckDestroy: testAccCheckGoneAfterDestroy("pangolin_site_resource", testAccCheckSiteResourceGone),
	})
}

func testAccSiteResourceConfigDisappears(siteName, name, destination, alias string) string {
	return fmt.Sprintf(`
provider "pangolin" {
    base_url = %[1]q
    token    = %[2]q
}

resource "pangolin_site" "test" {
    name    = %[4]q
    org_id  = %[3]q
}

resource "pangolin_site_resource" "test" {
    org_id      = %[3]q
    site_ids    = [pangolin_site.test.id]
    name        = %[5]q
    mode        = "host"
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
`, testURL, testToken, testOrgID, siteName, name, destination, alias)
}

// testAccCheckSiteResourceGone asks the API for the site resource and returns nil
// only when the lookup answers not-found, proving destroy actually removed it.
func testAccCheckSiteResourceGone(id string, attributes map[string]string) error {
	own, err := strconv.ParseInt(id, 10, 64)
	if err != nil {
		return fmt.Errorf("site resource id %q is not an integer", id)
	}

	c := client.NewClient(testURL, testToken)
	if _, err := c.GetSiteResource(context.Background(), attributes["org_id"], own); err == nil {
		return fmt.Errorf("site resource %q still exists on the API", id)
	} else if !client.IsNotFound(err) {
		return err
	}

	return nil
}
