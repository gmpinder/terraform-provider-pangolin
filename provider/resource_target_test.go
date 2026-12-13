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

func TestAccTarget_Basic(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("Acceptance tests skipped unless env 'TF_ACC' set")
	}

	// The parent resource and site fixture identities embed a random token
	// so parallel runs never share them.
	rName := testRandToken()

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccTargetConfig("10.0.0.1", 80, rName),
				ConfigStateChecks: []statecheck.StateCheck{
					// The site's server-allocated subnet must be present, even
					// with concurrent tests allocating their own.
					statecheck.ExpectKnownValue("pangolin_site.test", tfjsonpath.New("address"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue("pangolin_target.test", tfjsonpath.New("ip"), knownvalue.StringExact("10.0.0.1")),
					statecheck.ExpectKnownValue("pangolin_target.test", tfjsonpath.New("port"), knownvalue.Int32Exact(80)),
					statecheck.ExpectKnownValue("pangolin_target.test", tfjsonpath.New("id"), knownvalue.NotNull()),
				},
			},
			{
				Config: testAccTargetConfig("10.0.0.2", 443, rName),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("pangolin_target.test", tfjsonpath.New("ip"), knownvalue.StringExact("10.0.0.2")),
					statecheck.ExpectKnownValue("pangolin_target.test", tfjsonpath.New("port"), knownvalue.Int32Exact(443)),
				},
			},
		},
	})
}

// testAccDeleteTargetOutOfBand issues the DELETE a non-Terraform actor would
// issue for the target held in state: the target's own id.
func testAccDeleteTargetOutOfBand(ctx context.Context, id string, attributes map[string]string) error {
	own, err := strconv.ParseInt(id, 10, 64)
	if err != nil {
		return fmt.Errorf("target id %q is not an integer", id)
	}

	return client.NewClient(testURL, testToken).DeleteTarget(ctx, own)
}

// testAccTargetDisappearsChecks asserts the target's attributes. The
// out-of-band delete is added only by the step that expects a non-empty plan
// afterwards.
func testAccTargetDisappearsChecks() []statecheck.StateCheck {
	return []statecheck.StateCheck{
		statecheck.ExpectKnownValue("pangolin_target.test", tfjsonpath.New("ip"), knownvalue.StringExact("10.0.0.1")),
		statecheck.ExpectKnownValue("pangolin_target.test", tfjsonpath.New("port"), knownvalue.Int32Exact(80)),
		statecheck.ExpectKnownValue("pangolin_target.test", tfjsonpath.New("id"), knownvalue.NotNull()),
	}
}

// The out-of-band delete proves Read removes state and that CheckDestroy must
// tolerate a DELETE answering 404.
func TestAccTarget_Disappears(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("Acceptance tests skipped unless env 'TF_ACC' set")
	}

	// The parent resource and site fixture identities embed a random token
	// so parallel runs never share them.
	rName := testRandToken()

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				// Create and Read testing
				// The out-of-band delete in the state checks makes this step's
				// final plan non-empty: the target must be recreated. Disappears
				// scenario: https://developer.hashicorp.com/terraform/plugin/testing/testing-patterns#disappears-scenario
				Config: testAccTargetConfigDisappears(rName),
				ConfigStateChecks: append(testAccTargetDisappearsChecks(),
					testAccDeleteOutOfBandStateCheck("pangolin_target", "pangolin_target.test", testAccDeleteTargetOutOfBand),
				),
				ExpectNonEmptyPlan: true,
			},
			{
				// Recreate the target the out-of-band delete removed.
				Config:            testAccTargetConfigDisappears(rName),
				ConfigStateChecks: testAccTargetDisappearsChecks(),
			},
		},
		// Destroy testing: the target must be verifiably absent from the API
		// afterwards, and a second DELETE answering 404 must not fail.
		CheckDestroy: testAccCheckGoneAfterDestroy("pangolin_target", testAccCheckTargetGone),
	})
}

func testAccTargetConfigDisappears(rName string) string {
	return fmt.Sprintf(`
provider "pangolin" {
    base_url = %[1]q
    token    = %[2]q
}

resource "pangolin_resource" "test" {
    org_id    = %[3]q
    name      = "target-disappears-app-%[4]s"
    mode      = "http"
    subdomain = "target-disappears-%[4]s"
    domain_id = "local"
}

resource "pangolin_site" "test" {
    name = "target-site-%[4]s"
    org_id = %[3]q
}

resource "pangolin_target" "test" {
    resource_id = pangolin_resource.test.id
    site_id     = pangolin_site.test.id
    ip          = %[5]q
    port        = %[6]d
    enabled     = true
}
`, testURL, testToken, testOrgID, rName, "10.0.0.1", 80)
}

// testAccCheckTargetGone asks the API for the target and returns nil only when the
// lookup answers not-found, proving destroy actually removed it.
func testAccCheckTargetGone(id string, attributes map[string]string) error {
	own, err := strconv.ParseInt(id, 10, 64)
	if err != nil {
		return fmt.Errorf("target id %q is not an integer", id)
	}

	c := client.NewClient(testURL, testToken)
	if _, err := c.GetTarget(context.Background(), own); err == nil {
		return fmt.Errorf("target %q still exists on the API", id)
	} else if !client.IsNotFound(err) {
		return err
	}

	return nil
}

func testAccTargetConfig(ip string, port int, rName string) string {
	return fmt.Sprintf(`
provider "pangolin" {
	base_url = %[1]q
	token    = %[2]q
}

resource "pangolin_resource" "test" {
	org_id    = %[3]q
	name      = "target-test-app-%[6]s"
	mode      = "http"
	subdomain = "target-test-%[6]s"
	domain_id = "local"
}

resource "pangolin_site" "test" {
	name = "target-site-%[6]s"
	org_id = %[3]q
}

resource "pangolin_target" "test" {
	resource_id = pangolin_resource.test.id
	site_id     = pangolin_site.test.id
	ip          = %[4]q
	port        = %[5]d
	enabled     = true
}

resource "pangolin_target" "test_healthcheck" {
	resource_id = pangolin_resource.test.id
	site_id     = pangolin_site.test.id
	ip          = %[4]q
	port        = %[5]d
	enabled     = true

	health_check = {
		enabled  = true
		hostname = %[4]q
		port     = %[5]d
		headers = [
			{
				name  = "Host"
				value = "${pangolin_resource.test.subdomain}"
			}
		]
	}

}
`, testURL, testToken, testOrgID, ip, port, rName)
}

// TestAccTarget_HealthCheckEnabledSurvivesRefresh proves health_check.enabled
// survives a refresh even when it differs from the top-level target enabled
// flag. Read used to rebuild the health-check block from the top-level
// target.Enabled instead of the health check's own field, so the first re-read
// flipped health_check.enabled to the top-level value and left a permanent
// diff. This fixture sets the two flags to opposite values (top-level
// enabled = true, health_check.enabled = false): the buggy Read flips the
// health-check flag back to true, the refresh plan after apply is then
// non-empty, and the step fails. The ConfigStateChecks assert both flags
// directly, and the required empty final plan proves Read kept them.
func TestAccTarget_HealthCheckEnabledSurvivesRefresh(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("Acceptance tests skipped unless env 'TF_ACC' set")
	}

	// The parent resource and site fixture identities embed a random token
	// so parallel runs never share them.
	rName := testRandToken()

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccTargetConfigHealthCheckEnabledMismatch(rName),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("pangolin_target.test", tfjsonpath.New("ip"), knownvalue.StringExact("10.0.0.1")),
					statecheck.ExpectKnownValue("pangolin_target.test", tfjsonpath.New("port"), knownvalue.Int32Exact(80)),
					statecheck.ExpectKnownValue("pangolin_target.test", tfjsonpath.New("id"), knownvalue.NotNull()),
					// The top-level flag stays true...
					statecheck.ExpectKnownValue("pangolin_target.test", tfjsonpath.New("enabled"), knownvalue.Bool(true)),
					// ...while the health check's own enabled flag keeps
					// its configured false. It is a distinct field, not a
					// copy of the top-level flag.
					statecheck.ExpectKnownValue("pangolin_target.test", tfjsonpath.New("health_check").AtMapKey("enabled"), knownvalue.Bool(false)),
					// The fixture configures no headers, so the API returns
					// none for the health check. Read must emit
					// health_check.headers as a typed null in that case;
					// a DynamicPseudoType value breaks conversion.
					statecheck.ExpectKnownValue("pangolin_target.test", tfjsonpath.New("health_check").AtMapKey("headers"), knownvalue.Null()),
				},
			},
		},
		// Destroy testing: the target under test must be verifiably absent
		// from the API afterwards.
		CheckDestroy: testAccCheckGoneAfterDestroy("pangolin_target", testAccCheckTargetGone),
	})
}

func testAccTargetConfigHealthCheckEnabledMismatch(rName string) string {
	return fmt.Sprintf(`
provider "pangolin" {
	base_url = %[1]q
	token    = %[2]q
}

resource "pangolin_resource" "test" {
	org_id    = %[3]q
	name      = "target-hc-enabled-app-%[4]s"
	mode      = "http"
	subdomain = "target-hc-enabled-%[4]s"
	domain_id = "local"
}

resource "pangolin_site" "test" {
	name   = "target-site-%[4]s"
	org_id = %[3]q
}

resource "pangolin_target" "test" {
	resource_id = pangolin_resource.test.id
	site_id     = pangolin_site.test.id
	ip          = "10.0.0.1"
	port        = 80
	enabled     = true

	health_check = {
		enabled  = false
		hostname = "10.0.0.1"
		port     = 80
	}
}
`, testURL, testToken, testOrgID, rName)
}
