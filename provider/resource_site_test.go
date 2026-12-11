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

// testAccDeleteSiteOutOfBand issues the DELETE a non-Terraform actor would
// issue for the site held in state: the site's own numeric id.
func testAccDeleteSiteOutOfBand(ctx context.Context, id string, attributes map[string]string) error {
	own, err := strconv.ParseInt(id, 10, 64)
	if err != nil {
		return fmt.Errorf("site id %q is not an integer", id)
	}

	return client.NewClient(testURL, testToken).DeleteSite(ctx, own)
}

// testAccSiteDisappearsChecks asserts the site's attributes for the site named
// siteName. The out-of-band delete is added only by the step that expects a
// non-empty plan afterwards.
func testAccSiteDisappearsChecks(siteName string) []statecheck.StateCheck {
	return []statecheck.StateCheck{
		// The site's name and org_id are set by the config, and its id is
		// assigned by the API on create. The address is the subnet the
		// server allocates, so a not-null address proves the allocation
		// happened even with concurrent tests claiming subnets.
		statecheck.ExpectKnownValue("pangolin_site.test", tfjsonpath.New("name"), knownvalue.StringExact(siteName)),
		statecheck.ExpectKnownValue("pangolin_site.test", tfjsonpath.New("org_id"), knownvalue.StringExact(testOrgID)),
		statecheck.ExpectKnownValue("pangolin_site.test", tfjsonpath.New("id"), knownvalue.NotNull()),
		statecheck.ExpectKnownValue("pangolin_site.test", tfjsonpath.New("address"), knownvalue.NotNull()),
	}
}

// The out-of-band delete proves Read removes state and that CheckDestroy must
// tolerate a DELETE answering 404.
func TestAccSite_Disappears(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("Acceptance tests skipped unless env 'TF_ACC' set")
	}

	// The site name embeds a random token so parallel runs never share the
	// fixture identity.
	rName := testRandToken()
	siteName := fmt.Sprintf("test-site-gone-%s", rName)

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				// Create and Read testing
				// The out-of-band delete in the state checks makes this step's
				// final plan non-empty: the site must be recreated. Disappears
				// scenario: https://developer.hashicorp.com/terraform/plugin/testing/testing-patterns#disappears-scenario
				Config: testAccSiteConfigDisappears(siteName),
				ConfigStateChecks: append(testAccSiteDisappearsChecks(siteName),
					testAccDeleteOutOfBandStateCheck("pangolin_site", "pangolin_site.test", testAccDeleteSiteOutOfBand),
				),
				ExpectNonEmptyPlan: true,
			},
			{
				// Recreate the site the out-of-band delete removed.
				Config:            testAccSiteConfigDisappears(siteName),
				ConfigStateChecks: testAccSiteDisappearsChecks(siteName),
			},
		},
		// Destroy testing: the site must be verifiably absent from the API
		// afterwards, and a second DELETE answering 404 must not fail.
		// The site's state carries org_id, but the lookup is addressed by the
		// site's own id.
		CheckDestroy: testAccCheckGoneAfterDestroy("pangolin_site", testAccCheckSiteGone),
	})
}

func testAccSiteConfigDisappears(siteName string) string {
	return fmt.Sprintf(`
provider "pangolin" {
    base_url = %[1]q
    token    = %[2]q
}

resource "pangolin_site" "test" {
    name   = %[4]q
    org_id = %[3]q
}
`, testURL, testToken, testOrgID, siteName)
}

// testAccCheckSiteGone asks the API for the site and returns nil only when the
// lookup answers not-found, proving destroy actually removed it.
func testAccCheckSiteGone(id string, attributes map[string]string) error {
	own, err := strconv.ParseInt(id, 10, 64)
	if err != nil {
		return fmt.Errorf("site id %q is not an integer", id)
	}

	c := client.NewClient(testURL, testToken)
	if _, err := c.GetSite(context.Background(), attributes["org_id"], own); err == nil {
		return fmt.Errorf("site %q still exists on the API", id)
	} else if !client.IsNotFound(err) {
		return err
	}

	return nil
}
