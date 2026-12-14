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
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
)

func TestAccResource_BasicHTTP(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("Acceptance tests skipped unless env 'TF_ACC' set")
	}

	// The fixture identities embed a random token so parallel runs never
	// share a subdomain or name.
	rName := testRandToken()
	name := fmt.Sprintf("test-http-resource-%s", rName)
	subdomain := fmt.Sprintf("test-http-%s", rName)
	updatedName := fmt.Sprintf("test-http-resource-updated-%s", rName)
	updatedSubdomain := fmt.Sprintf("test-http-updated-%s", rName)

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				// Create and Read testing
				Config: testAccResourceConfigBasic(name, subdomain),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("name"), knownvalue.StringExact(name)),
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("mode"), knownvalue.StringExact("http")),
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("subdomain"), knownvalue.StringExact(subdomain)),
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("domain_id"), knownvalue.StringExact("local")),
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("id"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("nice_id"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("enabled"), knownvalue.Bool(true)),
				},
			},
			{
				// Update and Read testing
				Config: testAccResourceConfigUpdated(updatedName, updatedSubdomain),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("name"), knownvalue.StringExact(updatedName)),
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("ssl"), knownvalue.Bool(true)),
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("sticky_session"), knownvalue.Bool(true)),
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("block_access"), knownvalue.Bool(false)),
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("sso"), knownvalue.Bool(false)),
				},
			},
		},
	})
}

func TestAccResource_TCPNonHTTP(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("Acceptance tests skipped unless env 'TF_ACC' set")
	}

	// The resource name embeds a random token so parallel runs never share
	// the fixture identity. TCP mode has no subdomain.
	rName := testRandToken()
	name := fmt.Sprintf("test-tcp-resource-%s", rName)

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				// Create and Read testing
				Config: testAccResourceConfigTCPNonHTTP(name, 8080),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("name"), knownvalue.StringExact(name)),
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("mode"), knownvalue.StringExact("tcp")),
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("proxy_port"), knownvalue.Int32Exact(8080)),
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("proxy_protocol"), knownvalue.Bool(false)),
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("enabled"), knownvalue.Bool(true)),
				},
			},
			{
				// Update and Read testing
				Config: testAccResourceConfigTCPNonHTTPUpdated(name, 9090),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("proxy_port"), knownvalue.Int32Exact(9090)),
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("proxy_protocol"), knownvalue.Bool(true)),
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("proxy_protocol_version"), knownvalue.Int32Exact(2)),
				},
			},
		},
	})
}

func TestAccResource_UDPNonHTTP(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("Acceptance tests skipped unless env 'TF_ACC' set")
	}

	// The resource name embeds a random token so parallel runs never share
	// the fixture identity. UDP mode has no subdomain.
	rName := testRandToken()
	name := fmt.Sprintf("test-udp-resource-%s", rName)

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				// Create and Read testing
				Config: testAccResourceConfigUDPNonHTTP(name, 8081),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("name"), knownvalue.StringExact(name)),
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("mode"), knownvalue.StringExact("udp")),
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("proxy_port"), knownvalue.Int32Exact(8081)),
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("proxy_protocol"), knownvalue.Bool(false)),
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("enabled"), knownvalue.Bool(true)),
				},
			},
			{
				// Update and Read testing
				Config: testAccResourceConfigUDPNonHTTPUpdated(name, 9091),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("mode"), knownvalue.StringExact("udp")),
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("proxy_port"), knownvalue.Int32Exact(9091)),
				},
			},
		},
	})
}

func TestAccResource_WithRoles(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("Acceptance tests skipped unless env 'TF_ACC' set")
	}

	// The role and resource fixture identities embed a random token so
	// parallel runs never share them.
	rName := testRandToken()
	roleName := fmt.Sprintf("Test %s", rName)
	roleDescription := fmt.Sprintf("Test role %s", rName)
	name := fmt.Sprintf("test-roles-resource-%s", rName)
	subdomain := fmt.Sprintf("test-roles-%s", rName)
	updatedName := fmt.Sprintf("test-roles-resource-updated-%s", rName)

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				// Create and Read testing
				Config: testAccResourceConfigWithRoles(roleName, roleDescription, name, subdomain),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("sso"), knownvalue.Bool(true)),
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("name"), knownvalue.StringExact(name)),
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("roles"), knownvalue.ListSizeExact(1)),
				},
			},
			{
				// Update and Read testing
				Config: testAccResourceConfigWithRolesUpdated(updatedName, subdomain),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("sso"), knownvalue.Bool(true)),
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("name"), knownvalue.StringExact(updatedName)),
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("roles"), knownvalue.ListSizeExact(0)),
				},
			},
		},
	})
}

func TestAccResource_WithHeaders(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("Acceptance tests skipped unless env 'TF_ACC' set")
	}

	// The resource fixture identities embed a random token so parallel runs
	// never share them. The header contents themselves are content, not
	// identities, and stay fixed.
	rName := testRandToken()
	name := fmt.Sprintf("test-headers-resource-%s", rName)
	subdomain := fmt.Sprintf("test-headers-%s", rName)

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				// Create and Read testing
				Config: testAccResourceConfigWithHeaders(name, subdomain),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("headers"), knownvalue.ListSizeExact(2)),
					// The legacy check matched ANY element regardless of
					// position, so listContains keeps that order independence.
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("headers"), listContains(knownvalue.ObjectPartial(map[string]knownvalue.Check{
						"name":  knownvalue.StringExact("X-Custom-Header"),
						"value": knownvalue.StringExact("custom-value"),
					}))),
				},
			},
		},
	})
}

func TestAccResource_SSH(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("Acceptance tests skipped unless env 'TF_ACC' set")
	}

	// The fixture identities embed a random token so parallel runs never
	// share them.
	rName := testRandToken()
	name := fmt.Sprintf("test-ssh-resource-%s", rName)
	subdomain := fmt.Sprintf("test-ssh-%s", rName)

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				// Create and Read testing
				Config: testAccResourceConfigSSH(name, subdomain),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("name"), knownvalue.StringExact(name)),
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("mode"), knownvalue.StringExact("ssh")),
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("domain_id"), knownvalue.StringExact("local")),
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("subdomain"), knownvalue.StringExact(subdomain)),
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("id"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("nice_id"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("enabled"), knownvalue.Bool(true)),
				},
			},
		},
	})
}

func TestAccResource_RDP(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("Acceptance tests skipped unless env 'TF_ACC' set")
	}

	// The fixture identities embed a random token so parallel runs never
	// share them.
	rName := testRandToken()
	name := fmt.Sprintf("test-rdp-resource-%s", rName)
	subdomain := fmt.Sprintf("test-rdp-%s", rName)

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				// Create and Read testing
				Config: testAccResourceConfigRDP(name, subdomain),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("name"), knownvalue.StringExact(name)),
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("mode"), knownvalue.StringExact("rdp")),
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("domain_id"), knownvalue.StringExact("local")),
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("subdomain"), knownvalue.StringExact(subdomain)),
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("id"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("nice_id"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("enabled"), knownvalue.Bool(true)),
				},
			},
		},
	})
}

func TestAccResource_VNC(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("Acceptance tests skipped unless env 'TF_ACC' set")
	}

	// The fixture identities embed a random token so parallel runs never
	// share them.
	rName := testRandToken()
	name := fmt.Sprintf("test-vnc-resource-%s", rName)
	subdomain := fmt.Sprintf("test-vnc-%s", rName)

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				// Create and Read testing
				Config: testAccResourceConfigVNC(name, subdomain),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("name"), knownvalue.StringExact(name)),
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("mode"), knownvalue.StringExact("vnc")),
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("domain_id"), knownvalue.StringExact("local")),
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("subdomain"), knownvalue.StringExact(subdomain)),
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("id"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("nice_id"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("enabled"), knownvalue.Bool(true)),
				},
			},
		},
	})
}

func TestAccResource_Inference(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("Acceptance tests skipped unless env 'TF_ACC' set")
	}

	// The fixture identities embed a random token so parallel runs never
	// share them.
	rName := testRandToken()
	name := fmt.Sprintf("test-inference-resource-%s", rName)
	subdomain := fmt.Sprintf("test-inference-%s", rName)

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				// Create and Read testing
				Config: testAccResourceConfigInference(name, subdomain),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("name"), knownvalue.StringExact(name)),
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("mode"), knownvalue.StringExact("inference")),
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("domain_id"), knownvalue.StringExact("local")),
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("subdomain"), knownvalue.StringExact(subdomain)),
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("id"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("nice_id"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("enabled"), knownvalue.Bool(true)),
				},
			},
		},
	})
}

// testAccResourceDisappearsChecks asserts the resource's core attributes for
// the resource named name with subdomain subdomain. The out-of-band delete is
// added only by the step that expects a non-empty plan afterwards.
func testAccResourceDisappearsChecks(name, subdomain string) []statecheck.StateCheck {
	return []statecheck.StateCheck{
		statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("name"), knownvalue.StringExact(name)),
		statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("mode"), knownvalue.StringExact("http")),
		statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("subdomain"), knownvalue.StringExact(subdomain)),
		statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("domain_id"), knownvalue.StringExact("local")),
		statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("id"), knownvalue.NotNull()),
	}
}

// The out-of-band delete proves Read removes state and that CheckDestroy must
// tolerate a DELETE answering 404.
func TestAccResource_Disappears(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("Acceptance tests skipped unless env 'TF_ACC' set")
	}

	// The fixture identities embed a random token so parallel runs never
	// share them.
	rName := testRandToken()
	name := fmt.Sprintf("test-disappears-resource-%s", rName)
	subdomain := fmt.Sprintf("test-disappears-%s", rName)

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				// Create and Read testing
				// The out-of-band delete in the state checks makes this step's
				// final plan non-empty: the resource must be recreated.
				// Disappears scenario:
				// https://developer.hashicorp.com/terraform/plugin/testing/testing-patterns#disappears-scenario
				Config: testAccResourceConfigDisappears(name, subdomain),
				ConfigStateChecks: append(testAccResourceDisappearsChecks(name, subdomain),
					testAccDeleteOutOfBandStateCheck("pangolin_resource", "pangolin_resource.test", testAccDeleteResourceOutOfBand),
				),
				ExpectNonEmptyPlan: true,
			},
			{
				// Recreate the resource the out-of-band delete removed.
				Config:            testAccResourceConfigDisappears(name, subdomain),
				ConfigStateChecks: testAccResourceDisappearsChecks(name, subdomain),
			},
		},
		// Destroy testing: the resource must be verifiably absent from the API
		// afterwards, and a second DELETE answering 404 must not fail.
		CheckDestroy: testAccCheckGoneAfterDestroy("pangolin_resource", testAccCheckResourceGone),
	})
}

func testAccResourceConfigWithRolesUpdated(name, subdomain string) string {
	return fmt.Sprintf(`
provider "pangolin" {
    base_url = %[1]q
    token    = %[2]q
}

resource "pangolin_resource" "test" {
    org_id                   = %[3]q
    name                     = %[4]q
    mode                     = "http"
    subdomain                = %[5]q
    domain_id                = "local"
    enabled                  = true
    sso                      = true
}
`, testURL, testToken, testOrgID, name, subdomain)
}

func testAccResourceConfigWithRoles(roleName, roleDescription, name, subdomain string) string {
	return fmt.Sprintf(`
provider "pangolin" {
    base_url = %[1]q
    token    = %[2]q
}

resource "pangolin_role" "test" {
  org_id      = %[3]q
  name        = %[4]q
  description = %[5]q
}

resource "pangolin_resource" "test" {
    org_id                   = %[3]q
    name                     = %[6]q
    mode                     = "http"
    subdomain                = %[7]q
    domain_id                = "local"
    enabled                  = true
    sso                      = true
    roles                    = [pangolin_role.test.id]
}
`, testURL, testToken, testOrgID, roleName, roleDescription, name, subdomain)
}

func testAccResourceConfigWithEmailWhitelistUpdated(name, subdomain string) string {
	return fmt.Sprintf(`
provider "pangolin" {
    base_url = %[1]q
    token    = %[2]q
}

resource "pangolin_resource" "test" {
    org_id                   = %[3]q
    name                     = %[4]q
    mode                     = "http"
    subdomain                = %[5]q
    domain_id                = "local"
    email_whitelist_enabled  = true
    email_whitelist          = ["admin@example.com"]
    enabled                  = true
}
`, testURL, testToken, testOrgID, name, subdomain)
}

func testAccResourceConfigUDPNonHTTPUpdated(name string, port int) string {
	return fmt.Sprintf(`
provider "pangolin" {
    base_url = %[1]q
    token    = %[2]q
}

resource "pangolin_resource" "test" {
    org_id                    = %[3]q
    name                      = %[4]q
    mode                      = "udp"
    proxy_port                = %[5]d
    enabled                   = true
}
`, testURL, testToken, testOrgID, name, port)
}

func testAccResourceConfigUDPNonHTTP(name string, port int) string {
	return fmt.Sprintf(`
provider "pangolin" {
    base_url = %[1]q
    token    = %[2]q
}

resource "pangolin_resource" "test" {
    org_id     = %[3]q
    name       = %[4]q
    mode       = "udp"
    proxy_port = %[5]d
    enabled    = true
}
`, testURL, testToken, testOrgID, name, port)
}

func testAccResourceConfigTCPNonHTTPUpdated(name string, port int) string {
	return fmt.Sprintf(`
provider "pangolin" {
    base_url = %[1]q
    token    = %[2]q
}

resource "pangolin_resource" "test" {
    org_id                    = %[3]q
    name                      = %[4]q
    mode                      = "tcp"
    proxy_port                = %[5]d
    proxy_protocol            = true
    proxy_protocol_version    = 2
    enabled                   = true
}
`, testURL, testToken, testOrgID, name, port)
}

func testAccResourceConfigTCPNonHTTP(name string, port int) string {
	return fmt.Sprintf(`
provider "pangolin" {
    base_url = %[1]q
    token    = %[2]q
}

resource "pangolin_resource" "test" {
    org_id            = %[3]q
    name              = %[4]q
    mode              = "tcp"
    proxy_port        = %[5]d
    enabled           = true
}
`, testURL, testToken, testOrgID, name, port)
}

func testAccResourceConfigUpdated(name, subdomain string) string {
	return fmt.Sprintf(`
provider "pangolin" {
    base_url = %[1]q
    token    = %[2]q
}

resource "pangolin_resource" "test" {
    org_id              = %[3]q
    name                = %[4]q
    mode                = "http"
    subdomain           = %[5]q
    domain_id           = "local"
    ssl                 = true
    sticky_session      = true
    block_access        = false
    sso                 = false
    enabled             = true
}
`, testURL, testToken, testOrgID, name, subdomain)
}

func testAccResourceConfigDisappears(name, subdomain string) string {
	return fmt.Sprintf(`
provider "pangolin" {
    base_url = %[1]q
    token    = %[2]q
}

resource "pangolin_resource" "test" {
    org_id    = %[3]q
    name      = %[4]q
    mode      = "http"
    subdomain = %[5]q
    domain_id = "local"
    enabled   = true
}
`, testURL, testToken, testOrgID, name, subdomain)
}

// testAccDeleteResourceOutOfBand issues the DELETE a non-Terraform actor would
// issue for the resource held in state: its own numeric id.
func testAccDeleteResourceOutOfBand(ctx context.Context, id string, attributes map[string]string) error {
	own, err := strconv.ParseInt(id, 10, 64)
	if err != nil {
		return fmt.Errorf("resource id %q is not an integer", id)
	}

	return client.NewClient(testURL, testToken).DeleteResource(ctx, own)
}

// testAccCheckResourceGone asks the API for the resource and returns nil only
// when the lookup answers not-found, proving destroy actually removed it.
func testAccCheckResourceGone(id string, attributes map[string]string) error {
	own, err := strconv.ParseInt(id, 10, 64)
	if err != nil {
		return fmt.Errorf("resource id %q is not an integer", id)
	}

	c := client.NewClient(testURL, testToken)
	if _, err := c.GetResource(context.Background(), own); err == nil {
		return fmt.Errorf("resource %q still exists on the API", id)
	} else if !client.IsNotFound(err) {
		return err
	}

	return nil
}

func testAccResourceConfigBasic(name, subdomain string) string {
	return fmt.Sprintf(`
provider "pangolin" {
    base_url = %[1]q
    token    = %[2]q
}

resource "pangolin_resource" "test" {
    org_id    = %[3]q
    name      = %[4]q
    mode      = "http"
    subdomain = %[5]q
    domain_id = "local"
}
`, testURL, testToken, testOrgID, name, subdomain)
}

func testAccResourceConfigWithEmailWhitelist(name, subdomain string) string {
	return fmt.Sprintf(`
provider "pangolin" {
    base_url = %[1]q
    token    = %[2]q
}

resource "pangolin_resource" "test" {
    org_id                   = %[3]q
    name                     = %[4]q
    mode                     = "http"
    subdomain                = %[5]q
    domain_id                = "local"
    email_whitelist_enabled  = true
    email_whitelist          = ["test@example.com", "admin@example.com"]
    enabled                  = true
}
`, testURL, testToken, testOrgID, name, subdomain)
}

func testAccResourceConfigWithHeaders(name, subdomain string) string {
	return fmt.Sprintf(`
provider "pangolin" {
    base_url = %[1]q
    token    = %[2]q
}

resource "pangolin_resource" "test" {
    org_id            = %[3]q
    name              = %[4]q
    mode              = "http"
    subdomain         = %[5]q
    domain_id         = "local"
    enabled           = true

    headers = [
        {
            name  = "X-Custom-Header"
            value = "custom-value"
        },
        {
            name  = "X-Another-Header"
            value = "another-value"
        }
    ]
}
`, testURL, testToken, testOrgID, name, subdomain)
}

func testAccResourceConfigInference(name, subdomain string) string {
	return fmt.Sprintf(`
provider "pangolin" {
    base_url = %[1]q
    token    = %[2]q
}

resource "pangolin_resource" "test" {
    org_id    = %[3]q
    name      = %[4]q
    mode      = "inference"
    subdomain = %[5]q
    domain_id = "local"
    enabled   = true
}
`, testURL, testToken, testOrgID, name, subdomain)
}

func testAccResourceConfigVNC(name, subdomain string) string {
	return fmt.Sprintf(`
provider "pangolin" {
    base_url = %[1]q
    token    = %[2]q
}

resource "pangolin_resource" "test" {
    org_id    = %[3]q
    name      = %[4]q
    mode      = "vnc"
    subdomain = %[5]q
    domain_id = "local"
    enabled   = true
}
`, testURL, testToken, testOrgID, name, subdomain)
}

func testAccResourceConfigRDP(name, subdomain string) string {
	return fmt.Sprintf(`
provider "pangolin" {
    base_url = %[1]q
    token    = %[2]q
}

resource "pangolin_resource" "test" {
    org_id    = %[3]q
    name      = %[4]q
    mode      = "rdp"
    subdomain = %[5]q
    domain_id = "local"
    enabled   = true
}
`, testURL, testToken, testOrgID, name, subdomain)
}

func testAccResourceConfigSSH(name, subdomain string) string {
	return fmt.Sprintf(`
provider "pangolin" {
    base_url = %[1]q
    token    = %[2]q
}

resource "pangolin_resource" "test" {
    org_id    = %[3]q
    name      = %[4]q
    mode      = "ssh"
    subdomain = %[5]q
    domain_id = "local"
    enabled   = true
}
`, testURL, testToken, testOrgID, name, subdomain)
}

func TestAccResource_WithEmailWhitelist(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("Acceptance tests skipped unless env 'TF_ACC' set")
	}

	// The fixture identities embed a random token so parallel runs never
	// share them. The whitelist addresses themselves are content, not
	// identities, and stay fixed.
	rName := testRandToken()
	name := fmt.Sprintf("test-email-whitelist-resource-%s", rName)
	subdomain := fmt.Sprintf("test-email-%s", rName)
	updatedSubdomain := fmt.Sprintf("test-email-updated-%s", rName)

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				// Create and Read testing
				Config: testAccResourceConfigWithEmailWhitelist(name, subdomain),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("email_whitelist_enabled"), knownvalue.Bool(true)),
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("email_whitelist"), knownvalue.ListSizeExact(2)),
					// Membership is order independent, as the legacy
					// "email_whitelist.*" checks were.
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("email_whitelist"), listContains(
						knownvalue.StringExact("test@example.com"),
						knownvalue.StringExact("admin@example.com"),
					)),
				},
			},
			{
				// Update and Read testing
				Config: testAccResourceConfigWithEmailWhitelistUpdated(name, updatedSubdomain),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("email_whitelist"), knownvalue.ListSizeExact(1)),
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("email_whitelist"), listContains(knownvalue.StringExact("admin@example.com"))),
				},
			},
		},
	})
}

// TestAccResource_UpdateClearsRemovedOptionalAttribute proves that deleting
// an optional, clearable attribute from config clears it server-side. Update
// used to omit every wire key whose planned value was null (nil pointer
// dropped by omitempty), so the attribute stayed server-side and the next
// Read restored it: a permanent diff. Step 2 removes post_auth_path —
// Optional-only in http mode and nullable on the wire — and asserts it is
// null in state afterwards; the required empty refresh plan proves Read did
// not resurrect the old value.
func TestAccResource_UpdateClearsRemovedOptionalAttribute(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("Acceptance tests skipped unless env 'TF_ACC' set")
	}

	// The fixture identities embed a random token so parallel runs never
	// share them. The post_auth_path value itself is content, not an
	// identity, and stays fixed.
	rName := testRandToken()
	name := fmt.Sprintf("test-post-auth-path-resource-%s", rName)
	subdomain := fmt.Sprintf("test-post-auth-path-%s", rName)

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				// Create and Read testing: the attribute must land in state.
				Config: testAccResourceConfigPostAuthPath(name, subdomain),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("name"), knownvalue.StringExact(name)),
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("mode"), knownvalue.StringExact("http")),
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("subdomain"), knownvalue.StringExact(subdomain)),
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("post_auth_path"), knownvalue.StringExact("/post-auth-path")),
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("id"), knownvalue.NotNull()),
				},
			},
			{
				// Update and Read testing: removing post_auth_path from
				// config must clear it server-side. Without
				// ExpectNonEmptyPlan the step also demands empty
				// non-refresh and refresh plans, which is where a
				// resurrected value fails.
				Config: testAccResourceConfigPostAuthPathRemoved(name, subdomain),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("post_auth_path"), knownvalue.Null()),
				},
			},
		},
		// Destroy testing: the resource must be verifiably absent from the
		// API afterwards.
		CheckDestroy: testAccCheckGoneAfterDestroy("pangolin_resource", testAccCheckResourceGone),
	})
}

// resourceAPIStateCheck runs a callback against the Integration API for the
// resource instance held in state, so a step can assert server-side state the
// plan cannot see: Update's final state write always matches the plan, and
// gated Reads never resurrect, so state-level checks pass even while the
// server retains the previous value. Like deleteOutOfBandStateCheck, it
// asserts the instance's Terraform type, so an address copied from another
// construct fails loudly instead of querying the API for the wrong object.
type resourceAPIStateCheck struct {
	typeName     string
	resourceName string
	verify       func(ctx context.Context, c *client.Client, id int64) error
}

func (c resourceAPIStateCheck) CheckState(ctx context.Context, req statecheck.CheckStateRequest, resp *statecheck.CheckStateResponse) {
	r, err := stateResourceAtAddress(req.State, c.resourceName)
	if err != nil {
		resp.Error = fmt.Errorf("looking up %q in state: %w", c.resourceName, err)
		return
	}

	if r.Type != c.typeName {
		resp.Error = fmt.Errorf("found %q in state with type %q, expected type %q", c.resourceName, r.Type, c.typeName)
		return
	}

	idText, ok := stateAttributeValueToString(r.AttributeValues["id"])
	if !ok || idText == "" {
		resp.Error = fmt.Errorf("%q has no non-empty id attribute in the JSON state", c.resourceName)
		return
	}

	id, err := strconv.ParseInt(idText, 10, 64)
	if err != nil {
		resp.Error = fmt.Errorf("resource id %q is not an integer: %w", idText, err)
		return
	}

	resp.Error = c.verify(ctx, client.NewClient(testURL, testToken), id)
}

// testAccResourceAPIStateCheck builds the ConfigStateChecks form of an
// API-level assertion, mirroring testAccDeleteOutOfBandStateCheck: the
// instance's Terraform type must match typeName so a copy-pasted address
// naming another construct fails loudly, the verify callback rides the
// check's own context, the instance's numeric id comes from the JSON state
// under check, and a non-nil error fails the step with the callback's
// message. Failure messages must name the endpoint and the offending value.
func testAccResourceAPIStateCheck(typeName string, resourceName string, verify func(ctx context.Context, c *client.Client, id int64) error) statecheck.StateCheck {
	return resourceAPIStateCheck{typeName: typeName, resourceName: resourceName, verify: verify}
}

// testAccCheckResourceRequestHeadersCleared asserts the server holds no
// request headers for the resource. An update that merely omits the headers
// key leaves the server's value in place — stale headers keep being injected
// into proxied traffic — so only an explicit clear form removes them.
func testAccCheckResourceRequestHeadersCleared(ctx context.Context, c *client.Client, id int64) error {
	res, err := c.GetResource(ctx, id)
	if err != nil {
		return fmt.Errorf("GET /resource/%d: %w", id, err)
	}

	if len(res.RequestHeaders) > 0 {
		return fmt.Errorf("GET /resource/%d still holds requestHeaders after the config removed them: %v", id, res.RequestHeaders)
	}

	return nil
}

// testAccCheckResourceRolesEmpty asserts the server holds no role ids for the
// resource once sso is false. The server's roles setter accepts writes even
// when sso is false and retains the previous list when an update omits the
// key, so Update must always POST the planned list; GetResourceRoles filters
// the auto-attached admin role (client.ADMIN_ID) out of reads, so no id may
// remain server-side.
func testAccCheckResourceRolesEmpty(ctx context.Context, c *client.Client, id int64) error {
	roles, err := c.GetResourceRoles(ctx, id)
	if err != nil {
		return fmt.Errorf("GET /resource/%d/roles: %w", id, err)
	}

	if len(roles) > 0 {
		return fmt.Errorf("GET /resource/%d/roles still holds role ids after the sso=false update: %v (the admin role id %d is filtered client-side and must never appear)", id, roles, client.ADMIN_ID)
	}

	return nil
}

// testAccCheckResourceWhitelistHeld asserts the server still holds the email
// while the gate is off, pinning W2: the provider must not attempt any
// whitelist write while email_whitelist_enabled is false — the server 400s
// every write then — so the value set while the gate was on survives inert
// until the next gate-on update cleans it.
func testAccCheckResourceWhitelistHeld(ctx context.Context, c *client.Client, id int64, email string) error {
	emails, err := c.GetEmailWhiteList(ctx, id)
	if err != nil {
		return fmt.Errorf("GET /resource/%d/whitelist: %w", id, err)
	}

	for _, e := range emails {
		if e == email {
			return nil
		}
	}

	return fmt.Errorf("GET /resource/%d/whitelist no longer holds %q while the gate is off (the server 400s every write then); actual: %v", id, email, emails)
}

// testAccCheckResourceWhitelistEmpty asserts the server's whitelist is empty
// after the gate-on update POSTed the planned empty list and cleaned the
// stale value left behind while the gate was off.
func testAccCheckResourceWhitelistEmpty(ctx context.Context, c *client.Client, id int64) error {
	emails, err := c.GetEmailWhiteList(ctx, id)
	if err != nil {
		return fmt.Errorf("GET /resource/%d/whitelist: %w", id, err)
	}

	if len(emails) > 0 {
		return fmt.Errorf("GET /resource/%d/whitelist still holds %v after the gate-on update POSTed the planned empty list", id, emails)
	}

	return nil
}

// TestAccResource_UpdateClearsRemovedHeaders proves that removing the
// headers list from config clears it server-side and converges state to
// null. Update used to omit the headers wire key whenever the planned list
// was empty, so the server kept the old value, and Read never propagated
// API headers into state, so the stale list survived every refresh: a
// permanent diff. Step 2 removes headers and asserts the attribute is null
// in state; the required empty refresh plan proves Read did not resurrect
// the old list.
func TestAccResource_UpdateClearsRemovedHeaders(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("Acceptance tests skipped unless env 'TF_ACC' set")
	}

	// The fixture identities embed a random token so parallel runs never
	// share them. The header contents themselves are content, not
	// identities, and stay fixed.
	rName := testRandToken()
	name := fmt.Sprintf("test-clears-headers-resource-%s", rName)
	subdomain := fmt.Sprintf("test-clears-headers-%s", rName)

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				// Create and Read testing: the header must land in state.
				Config: testAccResourceConfigHeaders(name, subdomain),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("headers"), knownvalue.ListSizeExact(1)),
					// Membership is order independent, like the
					// TestAccResource_WithHeaders checks.
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("headers"), listContains(knownvalue.ObjectPartial(map[string]knownvalue.Check{
						"name":  knownvalue.StringExact("X-Convergence-Header"),
						"value": knownvalue.StringExact("convergence-value"),
					}))),
				},
			},
			{
				// Update and Read testing: removing headers from
				// config must clear them server-side. Without
				// ExpectNonEmptyPlan the step also demands empty
				// non-refresh and refresh plans, which is where a
				// resurrected value fails.
				Config: testAccResourceConfigHeadersRemoved(name, subdomain),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("headers"), knownvalue.Null()),
					// The state pin above cannot see server-side
					// residue: Update's final state write always
					// matches the plan. This API-level check queries
					// the server directly and fails while it still
					// holds the removed headers.
					testAccResourceAPIStateCheck("pangolin_resource", "pangolin_resource.test", testAccCheckResourceRequestHeadersCleared),
				},
			},
		},
		// Destroy testing: the resource must be verifiably absent from the
		// API afterwards.
		CheckDestroy: testAccCheckGoneAfterDestroy("pangolin_resource", testAccCheckResourceGone),
	})
}

// TestAccResource_HeadersExplicitEmptyListConverges proves that an explicit
// empty headers list converges. headers is Optional-only — no Computed, no
// Default, no plan modifiers — so the planned value is the config value
// verbatim and the framework treats [] and null as different. Read renders
// the API's empty list as ListNull unconditionally, so the empty list never
// survives a refresh: apply writes the planned [], the next refresh writes
// null, and the following plan diffs [] against null — a permanent diff.
// Step 1 converges state to null with headers absent, the prior-null state
// the explicit-empty step transitions from; step 2 sets headers = []
// explicitly and asserts state holds the empty list. Without
// ExpectNonEmptyPlan the step also demands empty non-refresh and refresh
// plans, which is where the unconditional ListNull rendering fails.
func TestAccResource_HeadersExplicitEmptyListConverges(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("Acceptance tests skipped unless env 'TF_ACC' set")
	}

	// The fixture identities embed a random token so parallel runs never
	// share them.
	rName := testRandToken()
	name := fmt.Sprintf("test-empty-headers-resource-%s", rName)
	subdomain := fmt.Sprintf("test-empty-headers-%s", rName)

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				// Create and Read testing: with headers absent from
				// config the planned value is null and state
				// converges to null — the prior-null state the
				// explicit-empty step below transitions from.
				Config: testAccResourceConfigHeadersBaseline(name, subdomain),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("headers"), knownvalue.Null()),
				},
			},
			{
				// Update and Read testing: headers = [] is set
				// explicitly, so the planned value is the empty list
				// itself. State must hold the empty list, and without
				// ExpectNonEmptyPlan the step also demands empty
				// non-refresh and refresh plans — the refresh is
				// where the unconditional ListNull rendering fails:
				// it nulls the state and the plan diffs the config's
				// [] against null.
				Config: testAccResourceConfigHeadersEmptyList(name, subdomain),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("headers"), knownvalue.ListSizeExact(0)),
				},
			},
		},
		// Destroy testing: the resource must be verifiably absent from the
		// API afterwards.
		CheckDestroy: testAccCheckGoneAfterDestroy("pangolin_resource", testAccCheckResourceGone),
	})
}

// TestAccResource_RolesConvergeWhenSsoDisabled proves that flipping sso to
// false converges the roles list: Update must always POST the planned roles
// list (empty here, since checkConflicts forbids sso=false with non-empty
// roles/users in config) and Read must always fetch the roles list, the
// client filtering the auto-attached admin role (id 1) out so state must
// never contain it. The server's roles setter accepts writes even when sso
// is false and the list endpoints return values regardless of sso. Step 2
// flips sso to false and removes roles from config; state must converge to
// the empty list, and the required empty refresh plan proves Read did not
// resurrect the stale role id.
//
// The users list is deliberately not covered here: no user-id fixture
// exists, and users share the exact same ungated code path as roles.
func TestAccResource_RolesConvergeWhenSsoDisabled(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("Acceptance tests skipped unless env 'TF_ACC' set")
	}

	// The role and resource fixture identities embed a random token so
	// parallel runs never share them.
	rName := testRandToken()
	roleName := fmt.Sprintf("Test %s", rName)
	roleDescription := fmt.Sprintf("Test role %s", rName)
	name := fmt.Sprintf("test-roles-converge-resource-%s", rName)
	subdomain := fmt.Sprintf("test-roles-converge-%s", rName)

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				// Create and Read testing with sso on and one real role.
				Config: testAccResourceConfigWithRoles(roleName, roleDescription, name, subdomain),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("sso"), knownvalue.Bool(true)),
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("roles"), knownvalue.ListSizeExact(1)),
				},
			},
			{
				// Update and Read testing: sso flips to false and
				// the roles attribute leaves the resource config,
				// while the role fixture stays byte-identical so it
				// has no diff and survives the step. Keeping it is
				// what gives the API check below its signal:
				// destroying the fixture would let the server's
				// role-deletion cleanup erase the association and
				// mask the defect. The empty planned list must still
				// be POSTed server-side and Read must fetch the list
				// regardless of the gate; state must converge to the
				// empty list.
				Config: testAccResourceConfigSsoDisabled(roleName, roleDescription, name, subdomain),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("sso"), knownvalue.Bool(false)),
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("roles"), knownvalue.ListSizeExact(0)),
					// The empty roles list above proves state
					// converged, not that the server agrees: an update
					// that skips the roles POST leaves the previous
					// list server-side. GetResourceRoles filters the
					// auto-attached admin role (client.ADMIN_ID) out,
					// so no id may remain.
					testAccResourceAPIStateCheck("pangolin_resource", "pangolin_resource.test", testAccCheckResourceRolesEmpty),
				},
			},
		},
		// Destroy testing: the resource must be verifiably absent from the
		// API afterwards.
		CheckDestroy: testAccCheckGoneAfterDestroy("pangolin_resource", testAccCheckResourceGone),
	})
}

// TestAccResource_EmailWhitelistClearsWhenGateDisabled proves the
// email-whitelist gate cycle (W2): the server 400s every whitelist write
// while email_whitelist_enabled is false — even an empty list — so Read
// must set the attribute to the empty list and skip the fetch when the gate
// is off, and Update must POST the planned list only when the gate is on.
// A stale server value set while the gate was on survives inert and is
// cleaned by the later gate-on update. Step 2 flips the gate off and is the
// regression step: state must clear without fetching, since the server
// would still hold the email and any fetch would be wrong while the gate
// is off. Step 3 flips the gate back on with the emails still absent; the
// gate-on update POSTs the planned empty list, cleaning the stale server
// value, and the later fetch then agrees.
func TestAccResource_EmailWhitelistClearsWhenGateDisabled(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("Acceptance tests skipped unless env 'TF_ACC' set")
	}

	// The fixture identities embed a random token so parallel runs never
	// share them. The whitelist address embeds the same token so every run
	// exercises a fresh email.
	rName := testRandToken()
	email := fmt.Sprintf("%s@example.com", rName)
	name := fmt.Sprintf("test-whitelist-gate-resource-%s", rName)
	subdomain := fmt.Sprintf("test-whitelist-gate-%s", rName)

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				// Create and Read testing with the gate on and one email.
				Config: testAccResourceConfigEmailWhitelistGate(name, subdomain, email),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("email_whitelist_enabled"), knownvalue.Bool(true)),
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("email_whitelist"), knownvalue.ListSizeExact(1)),
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("email_whitelist"), listContains(knownvalue.StringExact(email))),
				},
			},
			{
				// Update and Read testing: the gate flips to false and
				// the emails leave the config. Read must clear the
				// attribute to the empty list without fetching; the
				// server still holds the email and would 400 any write
				// while the gate is off. Without ExpectNonEmptyPlan the
				// step also demands empty refresh plans.
				Config: testAccResourceConfigEmailWhitelistGateOff(name, subdomain),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("email_whitelist_enabled"), knownvalue.Bool(false)),
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("email_whitelist"), knownvalue.ListSizeExact(0)),
					// W2 pin: the provider must not attempt any
					// whitelist write while the gate is off — the
					// server 400s every write then — so the stale
					// server value must still hold the email.
					testAccResourceAPIStateCheck("pangolin_resource", "pangolin_resource.test", func(ctx context.Context, c *client.Client, id int64) error {
						return testAccCheckResourceWhitelistHeld(ctx, c, id, email)
					}),
				},
			},
			{
				// Update and Read testing: the gate flips back on with
				// the emails still absent. The gate-on update POSTs the
				// planned empty list, cleaning the stale server value,
				// and the later fetch then agrees.
				Config: testAccResourceConfigEmailWhitelistGateOnEmpty(name, subdomain),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("email_whitelist_enabled"), knownvalue.Bool(true)),
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("email_whitelist"), knownvalue.ListSizeExact(0)),
					// The gate-on update POSTed the planned empty
					// list and cleaned the residue; the server must
					// agree, not just the state.
					testAccResourceAPIStateCheck("pangolin_resource", "pangolin_resource.test", testAccCheckResourceWhitelistEmpty),
				},
			},
		},
		// Destroy testing: the resource must be verifiably absent from the
		// API afterwards.
		CheckDestroy: testAccCheckGoneAfterDestroy("pangolin_resource", testAccCheckResourceGone),
	})
}

// TestAccResource_RolesRejectAdminRole proves naming the admin role in roles
// is rejected at plan time by the plan-time validator
// (resourceNoAdminRoleValidator), which rejects any roles list containing
// ADMIN_ID (1) with the message "roles must not include the admin role
// (id 1)". The step below asserts the plan fails with that error rather
// than reaching apply. The value can never converge: Pangolin auto-attaches
// each org's admin role to every resource and the API refuses to assign it
// ("Admin role cannot be assigned to resources"), while reads filter id 1
// out.
func TestAccResource_RolesRejectAdminRole(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("Acceptance tests skipped unless env 'TF_ACC' set")
	}

	// The fixture identities embed a random token so parallel runs never
	// share them.
	rName := testRandToken()
	name := fmt.Sprintf("test-admin-role-resource-%s", rName)
	subdomain := fmt.Sprintf("test-admin-role-%s", rName)

	// The plan-time validator must emit exactly this message:
	// "roles must not include the admin role (id 1): the admin role is
	// attached to every resource automatically"
	// The regexp matches that message only; it never matches the API's
	// apply-time "Admin role cannot be assigned to resources".
	wantError := regexp.MustCompile(`roles must not include the admin role`)

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				// roles = [1] names the org's admin role (ADMIN_ID). sso
				// must be true to set roles at all. The step must fail at
				// plan time with wantError.
				Config:      testAccResourceConfigWithAdminRole(name, subdomain),
				ExpectError: wantError,
			},
		},
	})
}

func testAccResourceConfigPostAuthPath(name, subdomain string) string {
	return fmt.Sprintf(`
provider "pangolin" {
    base_url = %[1]q
    token    = %[2]q
}

resource "pangolin_resource" "test" {
    org_id         = %[3]q
    name           = %[4]q
    mode           = "http"
    subdomain      = %[5]q
    domain_id      = "local"
    post_auth_path = "/post-auth-path"
    enabled        = true
}
`, testURL, testToken, testOrgID, name, subdomain)
}

func testAccResourceConfigPostAuthPathRemoved(name, subdomain string) string {
	return fmt.Sprintf(`
provider "pangolin" {
    base_url = %[1]q
    token    = %[2]q
}

resource "pangolin_resource" "test" {
    org_id    = %[3]q
    name      = %[4]q
    mode      = "http"
    subdomain = %[5]q
    domain_id = "local"
    enabled   = true
}
`, testURL, testToken, testOrgID, name, subdomain)
}

func testAccResourceConfigWithAdminRole(name, subdomain string) string {
	return fmt.Sprintf(`
provider "pangolin" {
    base_url = %[1]q
    token    = %[2]q
}

resource "pangolin_resource" "test" {
    org_id    = %[3]q
    name      = %[4]q
    mode      = "http"
    subdomain = %[5]q
    domain_id = "local"
    enabled   = true
    sso       = true
    roles     = [1]
}
`, testURL, testToken, testOrgID, name, subdomain)
}

func testAccResourceConfigHeaders(name, subdomain string) string {
	return fmt.Sprintf(`
provider "pangolin" {
    base_url = %[1]q
    token    = %[2]q
}

resource "pangolin_resource" "test" {
    org_id    = %[3]q
    name      = %[4]q
    mode      = "http"
    subdomain = %[5]q
    domain_id = "local"
    enabled   = true

    headers = [
        {
            name  = "X-Convergence-Header"
            value = "convergence-value"
        }
    ]
}
`, testURL, testToken, testOrgID, name, subdomain)
}

func testAccResourceConfigHeadersRemoved(name, subdomain string) string {
	return fmt.Sprintf(`
provider "pangolin" {
    base_url = %[1]q
    token    = %[2]q
}

resource "pangolin_resource" "test" {
    org_id    = %[3]q
    name      = %[4]q
    mode      = "http"
    subdomain = %[5]q
    domain_id = "local"
    enabled   = true
}
`, testURL, testToken, testOrgID, name, subdomain)
}

// testAccResourceConfigHeadersBaseline is the http fixture with no headers
// attribute at all: the planned value is null, so state converges to null.
func testAccResourceConfigHeadersBaseline(name, subdomain string) string {
	return fmt.Sprintf(`
provider "pangolin" {
    base_url = %[1]q
    token    = %[2]q
}

resource "pangolin_resource" "test" {
    org_id    = %[3]q
    name      = %[4]q
    mode      = "http"
    subdomain = %[5]q
    domain_id = "local"
    enabled   = true
}
`, testURL, testToken, testOrgID, name, subdomain)
}

// testAccResourceConfigHeadersEmptyList sets headers to an empty list
// explicitly — the attribute is present in config with a zero-element list
// literal, not omitted, so the planned value is [] and not null.
func testAccResourceConfigHeadersEmptyList(name, subdomain string) string {
	return fmt.Sprintf(`
provider "pangolin" {
    base_url = %[1]q
    token    = %[2]q
}

resource "pangolin_resource" "test" {
    org_id    = %[3]q
    name      = %[4]q
    mode      = "http"
    subdomain = %[5]q
    domain_id = "local"
    enabled   = true

    headers = []
}
`, testURL, testToken, testOrgID, name, subdomain)
}

func testAccResourceConfigSsoDisabled(roleName, roleDescription, name, subdomain string) string {
	return fmt.Sprintf(`
provider "pangolin" {
    base_url = %[1]q
    token    = %[2]q
}

resource "pangolin_role" "test" {
  org_id      = %[3]q
  name        = %[4]q
  description = %[5]q
}

resource "pangolin_resource" "test" {
    org_id    = %[3]q
    name      = %[6]q
    mode      = "http"
    subdomain = %[7]q
    domain_id = "local"
    enabled   = true
    sso       = false
}
`, testURL, testToken, testOrgID, roleName, roleDescription, name, subdomain)
}

func testAccResourceConfigEmailWhitelistGate(name, subdomain, email string) string {
	return fmt.Sprintf(`
provider "pangolin" {
    base_url = %[1]q
    token    = %[2]q
}

resource "pangolin_resource" "test" {
    org_id                   = %[3]q
    name                     = %[4]q
    mode                     = "http"
    subdomain                = %[5]q
    domain_id                = "local"
    email_whitelist_enabled  = true
    email_whitelist          = [%[6]q]
    enabled                  = true
}
`, testURL, testToken, testOrgID, name, subdomain, email)
}

func testAccResourceConfigEmailWhitelistGateOff(name, subdomain string) string {
	return fmt.Sprintf(`
provider "pangolin" {
    base_url = %[1]q
    token    = %[2]q
}

resource "pangolin_resource" "test" {
    org_id                   = %[3]q
    name                     = %[4]q
    mode                     = "http"
    subdomain                = %[5]q
    domain_id                = "local"
    email_whitelist_enabled  = false
    enabled                  = true
}
`, testURL, testToken, testOrgID, name, subdomain)
}

func testAccResourceConfigEmailWhitelistGateOnEmpty(name, subdomain string) string {
	return fmt.Sprintf(`
provider "pangolin" {
    base_url = %[1]q
    token    = %[2]q
}

resource "pangolin_resource" "test" {
    org_id                   = %[3]q
    name                     = %[4]q
    mode                     = "http"
    subdomain                = %[5]q
    domain_id                = "local"
    email_whitelist_enabled  = true
    enabled                  = true
}
`, testURL, testToken, testOrgID, name, subdomain)
}
