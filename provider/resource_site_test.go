package provider

import (
	"context"
	"fmt"
	"os"
	"regexp"
	"strconv"
	"testing"

	"github.com/gmpinder/terraform-provider-pangolin/internal/client"
	"github.com/hashicorp/terraform-plugin-testing/compare"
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

// TestAccSite_Basic covers the nice_id round-trip: a multi-character
// nice_id in the lowercase/digit/hyphen class must pass plan-time
// validation, land in state on create, survive Read, and an updated
// value must land in state on update. The provider-side contract is
// ^[a-z0-9-]+; the API itself accepts any 1-255 character string and
// enforces per-org uniqueness with a 409, so the fixtures embed the
// random token. Against the single-character regex this fails at plan
// time on the first step, before any API call.
func TestAccSite_Basic(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("Acceptance tests skipped unless env 'TF_ACC' set")
	}

	// The site name and both nice_id values embed a random token so
	// parallel runs never share the fixture identity: nice_id is unique
	// per organization.
	rName := testRandToken()
	siteName := fmt.Sprintf("test-site-%s", rName)
	niceID := fmt.Sprintf("test-site-nice-%s", rName)
	updatedNiceID := fmt.Sprintf("test-site-nice-updated-%s", rName)

	// siteID pins the numeric id the API assigns at create time across
	// every step so a silent destroy+recreate cannot pass while the plan
	// looks clean: the nice_id change must be an in-place update.
	siteID := statecheck.CompareValue(compare.ValuesSame())

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckGoneAfterDestroy("pangolin_site", testAccCheckSiteGone),
		Steps: []resource.TestStep{
			// Create and Read testing: the multi-character nice_id must
			// land in state exactly as configured.
			{
				Config: testAccSiteConfigNiceID(siteName, niceID),
				ConfigStateChecks: []statecheck.StateCheck{
					siteID.AddStateValue("pangolin_site.test", tfjsonpath.New("id")),
					statecheck.ExpectKnownValue("pangolin_site.test", tfjsonpath.New("org_id"), knownvalue.StringExact(testOrgID)),
					statecheck.ExpectKnownValue("pangolin_site.test", tfjsonpath.New("name"), knownvalue.StringExact(siteName)),
					statecheck.ExpectKnownValue("pangolin_site.test", tfjsonpath.New("nice_id"), knownvalue.StringExact(niceID)),
					statecheck.ExpectKnownValue("pangolin_site.test", tfjsonpath.New("id"), knownvalue.NotNull()),
					// The address is the subnet the server allocates, so a
					// not-null address proves the allocation happened even
					// with concurrent tests claiming subnets.
					statecheck.ExpectKnownValue("pangolin_site.test", tfjsonpath.New("address"), knownvalue.NotNull()),
				},
			},
			// Update and Read testing: the updated nice_id must land in
			// state while the site id (siteID above) holds.
			{
				Config: testAccSiteConfigNiceID(siteName, updatedNiceID),
				ConfigStateChecks: []statecheck.StateCheck{
					siteID.AddStateValue("pangolin_site.test", tfjsonpath.New("id")),
					statecheck.ExpectKnownValue("pangolin_site.test", tfjsonpath.New("org_id"), knownvalue.StringExact(testOrgID)),
					statecheck.ExpectKnownValue("pangolin_site.test", tfjsonpath.New("name"), knownvalue.StringExact(siteName)),
					statecheck.ExpectKnownValue("pangolin_site.test", tfjsonpath.New("nice_id"), knownvalue.StringExact(updatedNiceID)),
				},
			},
		},
	})
}

// TestAccSite_InvalidNiceId proves the nice_id character class is enforced
// at plan time: an out-of-class value must be rejected with a diagnostic
// naming the attribute, before the provider ever calls the API. The
// contract is ^[a-z0-9-]+$ — lowercase letters, digits, hyphens. Each step
// below violates exactly one class boundary on its own, so a validator
// widened to accept any one of them (say, a class that grew uppercase or
// underscore but not space) fails the step for the class it wrongly
// accepts; the composite step rejects all three at once. Any step also
// fails if the validator is removed entirely, since the value would then
// apply cleanly and produce no diagnostic.
func TestAccSite_InvalidNiceId(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("Acceptance tests skipped unless env 'TF_ACC' set")
	}

	rName := testRandToken()
	siteName := fmt.Sprintf("test-site-invalid-nice-%s", rName)
	// testRandToken is lowercase alphanumeric only, so the token itself
	// never violates the class: in each value below the only out-of-class
	// characters are the deliberate ones.
	wantError := regexp.MustCompile(`(?i)nice_id.*Should be lowercase with hyphens`)

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				// Composite: uppercase letters, an underscore, and a
				// space — all outside the lowercase/digit/hyphen class.
				Config:      testAccSiteConfigNiceID(siteName, fmt.Sprintf("Test_Site %s", rName)),
				ExpectError: wantError,
			},
			{
				// Uppercase only: every other character is in-class.
				Config:      testAccSiteConfigNiceID(siteName, fmt.Sprintf("TestSite-%s", rName)),
				ExpectError: wantError,
			},
			{
				// Underscore only.
				Config:      testAccSiteConfigNiceID(siteName, fmt.Sprintf("site_%s", rName)),
				ExpectError: wantError,
			},
			{
				// Space only.
				Config:      testAccSiteConfigNiceID(siteName, fmt.Sprintf("test site-%s", rName)),
				ExpectError: wantError,
			},
		},
	})
}

// testAccSiteConfigNiceID renders the site fixture with an explicit
// nice_id. The round-trip and validation tests share it: the validation
// fixture simply passes an out-of-class value.
func testAccSiteConfigNiceID(siteName, niceID string) string {
	return fmt.Sprintf(`
provider "pangolin" {
    base_url = %[1]q
    token    = %[2]q
}

resource "pangolin_site" "test" {
    name    = %[3]q
    org_id  = %[4]q
    nice_id = %[5]q
}
`, testURL, testToken, siteName, testOrgID, niceID)
}
