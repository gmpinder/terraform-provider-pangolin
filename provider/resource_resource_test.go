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

// TestAccResource_RolesRejectAdminRole proves naming the admin role in roles
// is rejected at plan time. Pangolin auto-attaches each org's admin role to
// every resource and the API refuses to assign it ("Admin role cannot be
// assigned to resources"), while reads filter id 1 out, so the value can
// never converge. The agreed fix is a plan-time validator rejecting ADMIN_ID
// (1); this step must then fail the plan with wantError below, not with the
// API error at apply. Until that validator exists the step is red: the plan
// succeeds and apply dies with the API error, which wantError deliberately
// does not match.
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
