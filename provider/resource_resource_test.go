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

func TestAccResource_BasicHTTP(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("Acceptance tests skipped unless env 'TF_ACC' set")
	}

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				// Create and Read testing
				Config: testAccResourceConfigBasic(),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("name"), knownvalue.StringExact("test-http-resource")),
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("mode"), knownvalue.StringExact("http")),
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("subdomain"), knownvalue.StringExact("test-http")),
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("domain_id"), knownvalue.StringExact("local")),
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("id"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("nice_id"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("enabled"), knownvalue.Bool(true)),
				},
			},
			{
				// Update and Read testing
				Config: testAccResourceConfigUpdated(),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("name"), knownvalue.StringExact("test-http-resource-updated")),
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

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				// Create and Read testing
				Config: testAccResourceConfigTCPNonHTTP(8080),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("name"), knownvalue.StringExact("test-tcp-resource")),
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("mode"), knownvalue.StringExact("tcp")),
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("proxy_port"), knownvalue.Int32Exact(8080)),
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("proxy_protocol"), knownvalue.Bool(false)),
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("enabled"), knownvalue.Bool(true)),
				},
			},
			{
				// Update and Read testing
				Config: testAccResourceConfigTCPNonHTTPUpdated(9090),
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

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				// Create and Read testing
				Config: testAccResourceConfigUDPNonHTTP(8081),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("name"), knownvalue.StringExact("test-udp-resource")),
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("mode"), knownvalue.StringExact("udp")),
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("proxy_port"), knownvalue.Int32Exact(8081)),
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("proxy_protocol"), knownvalue.Bool(false)),
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("enabled"), knownvalue.Bool(true)),
				},
			},
			{
				// Update and Read testing
				Config: testAccResourceConfigUDPNonHTTPUpdated(9091),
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

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				// Create and Read testing
				Config: testAccResourceConfigWithRoles(),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("sso"), knownvalue.Bool(true)),
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("name"), knownvalue.StringExact("test-roles-resource")),
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("roles"), knownvalue.ListSizeExact(1)),
				},
			},
			{
				// Update and Read testing
				Config: testAccResourceConfigWithRolesUpdated(),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("sso"), knownvalue.Bool(true)),
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("name"), knownvalue.StringExact("test-roles-resource-updated")),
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

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				// Create and Read testing
				Config: testAccResourceConfigWithHeaders(),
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

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				// Create and Read testing
				Config: testAccResourceConfigSSH(),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("name"), knownvalue.StringExact("test-ssh-resource")),
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("mode"), knownvalue.StringExact("ssh")),
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("domain_id"), knownvalue.StringExact("local")),
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("subdomain"), knownvalue.StringExact("test-ssh")),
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

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				// Create and Read testing
				Config: testAccResourceConfigRDP(),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("name"), knownvalue.StringExact("test-rdp-resource")),
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("mode"), knownvalue.StringExact("rdp")),
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("domain_id"), knownvalue.StringExact("local")),
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("subdomain"), knownvalue.StringExact("test-rdp")),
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

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				// Create and Read testing
				Config: testAccResourceConfigVNC(),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("name"), knownvalue.StringExact("test-vnc-resource")),
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("mode"), knownvalue.StringExact("vnc")),
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("domain_id"), knownvalue.StringExact("local")),
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("subdomain"), knownvalue.StringExact("test-vnc")),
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

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				// Create and Read testing
				Config: testAccResourceConfigInference(),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("name"), knownvalue.StringExact("test-inference-resource")),
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("mode"), knownvalue.StringExact("inference")),
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("domain_id"), knownvalue.StringExact("local")),
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("subdomain"), knownvalue.StringExact("test-inference")),
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("id"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("nice_id"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("enabled"), knownvalue.Bool(true)),
				},
			},
		},
	})
}

// testAccResourceDisappearsChecks asserts the resource's core attributes. The
// out-of-band delete is added only by the step that expects a non-empty plan
// afterwards.
func testAccResourceDisappearsChecks() []statecheck.StateCheck {
	return []statecheck.StateCheck{
		statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("name"), knownvalue.StringExact("test-disappears-resource")),
		statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("mode"), knownvalue.StringExact("http")),
		statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("subdomain"), knownvalue.StringExact("test-disappears")),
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

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				// Create and Read testing
				// The out-of-band delete in the state checks makes this step's
				// final plan non-empty: the resource must be recreated.
				// Disappears scenario:
				// https://developer.hashicorp.com/terraform/plugin/testing/testing-patterns#disappears-scenario
				Config: testAccResourceConfigDisappears(),
				ConfigStateChecks: append(testAccResourceDisappearsChecks(),
					testAccDeleteOutOfBandStateCheck("pangolin_resource", "pangolin_resource.test", testAccDeleteResourceOutOfBand),
				),
				ExpectNonEmptyPlan: true,
			},
			{
				// Recreate the resource the out-of-band delete removed.
				Config:            testAccResourceConfigDisappears(),
				ConfigStateChecks: testAccResourceDisappearsChecks(),
			},
		},
		// Destroy testing: the resource must be verifiably absent from the API
		// afterwards, and a second DELETE answering 404 must not fail.
		CheckDestroy: testAccCheckGoneAfterDestroy("pangolin_resource", testAccCheckResourceGone),
	})
}

func testAccResourceConfigWithRolesUpdated() string {
	return fmt.Sprintf(`
provider "pangolin" {
    base_url = %[1]q
    token    = %[2]q
}

resource "pangolin_resource" "test" {
    org_id                   = %[3]q
    name                     = "test-roles-resource-updated"
    mode                     = "http"
    subdomain                = "test-roles"
    domain_id                = "local"
    enabled                  = true
    sso                      = true
}
`, testURL, testToken, testOrgID)
}

func testAccResourceConfigWithRoles() string {
	return fmt.Sprintf(`
provider "pangolin" {
    base_url = %[1]q
    token    = %[2]q
}

resource "pangolin_role" "test" {
  org_id      = %[3]q
  name        = "Test"
  description = "Test role"
}

resource "pangolin_resource" "test" {
    org_id                   = %[3]q
    name                     = "test-roles-resource"
    mode                     = "http"
    subdomain                = "test-roles"
    domain_id                = "local"
    enabled                  = true
    sso                      = true
    roles                    = [pangolin_role.test.id]
}
`, testURL, testToken, testOrgID)
}

func testAccResourceConfigWithEmailWhitelistUpdated() string {
	return fmt.Sprintf(`
provider "pangolin" {
    base_url = %[1]q
    token    = %[2]q
}

resource "pangolin_resource" "test" {
    org_id                   = %[3]q
    name                     = "test-email-whitelist-resource"
    mode                     = "http"
    subdomain                = "test-email-updated"
    domain_id                = "local"
    email_whitelist_enabled  = true
    email_whitelist          = ["admin@example.com"]
    enabled                  = true
}
`, testURL, testToken, testOrgID)
}

func testAccResourceConfigUDPNonHTTPUpdated(port int) string {
	return fmt.Sprintf(`
provider "pangolin" {
    base_url = %[1]q
    token    = %[2]q
}

resource "pangolin_resource" "test" {
    org_id                    = %[3]q
    name                      = "test-udp-resource"
    mode                      = "udp"
    proxy_port                = %[4]d
    enabled                   = true
}
`, testURL, testToken, testOrgID, port)
}

func testAccResourceConfigUDPNonHTTP(port int) string {
	return fmt.Sprintf(`
provider "pangolin" {
    base_url = %[1]q
    token    = %[2]q
}

resource "pangolin_resource" "test" {
    org_id     = %[3]q
    name       = "test-udp-resource"
    mode       = "udp"
    proxy_port = %[4]d
    enabled    = true
}
`, testURL, testToken, testOrgID, port)
}

func testAccResourceConfigTCPNonHTTPUpdated(port int) string {
	return fmt.Sprintf(`
provider "pangolin" {
    base_url = %[1]q
    token    = %[2]q
}

resource "pangolin_resource" "test" {
    org_id                    = %[3]q
    name                      = "test-tcp-resource"
    mode                      = "tcp"
    proxy_port                = %[4]d
    proxy_protocol            = true
    proxy_protocol_version    = 2
    enabled                   = true
}
`, testURL, testToken, testOrgID, port)
}

func testAccResourceConfigTCPNonHTTP(port int) string {
	return fmt.Sprintf(`
provider "pangolin" {
    base_url = %[1]q
    token    = %[2]q
}

resource "pangolin_resource" "test" {
    org_id            = %[3]q
    name              = "test-tcp-resource"
    mode              = "tcp"
    proxy_port        = %[4]d
    enabled           = true
}
`, testURL, testToken, testOrgID, port)
}

func testAccResourceConfigUpdated() string {
	return fmt.Sprintf(`
provider "pangolin" {
    base_url = %[1]q
    token    = %[2]q
}

resource "pangolin_resource" "test" {
    org_id              = %[3]q
    name                = "test-http-resource-updated"
    mode                = "http"
    subdomain           = "test-http-updated"
    domain_id           = "local"
    ssl                 = true
    sticky_session      = true
    block_access        = false
    sso                 = false
    enabled             = true
}
`, testURL, testToken, testOrgID)
}

func testAccResourceConfigDisappears() string {
	return fmt.Sprintf(`
provider "pangolin" {
    base_url = %[1]q
    token    = %[2]q
}

resource "pangolin_resource" "test" {
    org_id    = %[3]q
    name      = "test-disappears-resource"
    mode      = "http"
    subdomain = "test-disappears"
    domain_id = "local"
    enabled   = true
}
`, testURL, testToken, testOrgID)
}

// testAccDeleteResourceOutOfBand issues the DELETE a non-Terraform actor would
// issue for the resource held in state: its own numeric id.
func testAccDeleteResourceOutOfBand(id string, attributes map[string]string) error {
	own, err := strconv.ParseInt(id, 10, 64)
	if err != nil {
		return fmt.Errorf("resource id %q is not an integer", id)
	}

	return client.NewClient(testURL, testToken).DeleteResource(own)
}

// testAccCheckResourceGone asks the API for the resource and returns nil only
// when the lookup answers not-found, proving destroy actually removed it.
func testAccCheckResourceGone(id string, attributes map[string]string) error {
	own, err := strconv.ParseInt(id, 10, 64)
	if err != nil {
		return fmt.Errorf("resource id %q is not an integer", id)
	}

	c := client.NewClient(testURL, testToken)
	if _, err := c.GetResource(own); err == nil {
		return fmt.Errorf("resource %q still exists on the API", id)
	} else if !client.IsNotFound(err) {
		return err
	}

	return nil
}

func testAccResourceConfigBasic() string {
	return fmt.Sprintf(`
provider "pangolin" {
    base_url = %[1]q
    token    = %[2]q
}

resource "pangolin_resource" "test" {
    org_id    = %[3]q
    name      = "test-http-resource"
    mode      = "http"
    subdomain = "test-http"
    domain_id = "local"
}
`, testURL, testToken, testOrgID)
}

func testAccResourceConfigWithEmailWhitelist() string {
	return fmt.Sprintf(`
provider "pangolin" {
    base_url = %[1]q
    token    = %[2]q
}

resource "pangolin_resource" "test" {
    org_id                   = %[3]q
    name                     = "test-email-whitelist-resource"
    mode                     = "http"
    subdomain                = "test-email"
    domain_id                = "local"
    email_whitelist_enabled  = true
    email_whitelist          = ["test@example.com", "admin@example.com"]
    enabled                  = true
}
`, testURL, testToken, testOrgID)
}

func testAccResourceConfigWithHeaders() string {
	return fmt.Sprintf(`
provider "pangolin" {
    base_url = %[1]q
    token    = %[2]q
}

resource "pangolin_resource" "test" {
    org_id            = %[3]q
    name              = "test-headers-resource"
    mode              = "http"
    subdomain         = "test-headers"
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
`, testURL, testToken, testOrgID)
}

func testAccResourceConfigInference() string {
	return fmt.Sprintf(`
provider "pangolin" {
    base_url = %[1]q
    token    = %[2]q
}

resource "pangolin_resource" "test" {
    org_id    = %[3]q
    name      = "test-inference-resource"
    mode      = "inference"
    subdomain = "test-inference"
    domain_id = "local"
    enabled   = true
}
`, testURL, testToken, testOrgID)
}

func testAccResourceConfigVNC() string {
	return fmt.Sprintf(`
provider "pangolin" {
    base_url = %[1]q
    token    = %[2]q
}

resource "pangolin_resource" "test" {
    org_id    = %[3]q
    name      = "test-vnc-resource"
    mode      = "vnc"
    subdomain = "test-vnc"
    domain_id = "local"
    enabled   = true
}
`, testURL, testToken, testOrgID)
}

func testAccResourceConfigRDP() string {
	return fmt.Sprintf(`
provider "pangolin" {
    base_url = %[1]q
    token    = %[2]q
}

resource "pangolin_resource" "test" {
    org_id    = %[3]q
    name      = "test-rdp-resource"
    mode      = "rdp"
    subdomain = "test-rdp"
    domain_id = "local"
    enabled   = true
}
`, testURL, testToken, testOrgID)
}

func testAccResourceConfigSSH() string {
	return fmt.Sprintf(`
provider "pangolin" {
    base_url = %[1]q
    token    = %[2]q
}

resource "pangolin_resource" "test" {
    org_id    = %[3]q
    name      = "test-ssh-resource"
    mode      = "ssh"
    subdomain = "test-ssh"
    domain_id = "local"
    enabled   = true
}
`, testURL, testToken, testOrgID)
}

func TestAccResource_WithEmailWhitelist(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("Acceptance tests skipped unless env 'TF_ACC' set")
	}

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				// Create and Read testing
				Config: testAccResourceConfigWithEmailWhitelist(),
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
				Config: testAccResourceConfigWithEmailWhitelistUpdated(),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("email_whitelist"), knownvalue.ListSizeExact(1)),
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("email_whitelist"), listContains(knownvalue.StringExact("admin@example.com"))),
				},
			},
		},
	})
}
