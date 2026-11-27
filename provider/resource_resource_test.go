package provider

import (
	"fmt"
	"os"
	"strconv"
	"testing"

	"github.com/gmpinder/terraform-provider-pangolin/internal/client"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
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
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("pangolin_resource.test", "name", "test-http-resource"),
					resource.TestCheckResourceAttr("pangolin_resource.test", "mode", "http"),
					resource.TestCheckResourceAttr("pangolin_resource.test", "subdomain", "test-http"),
					resource.TestCheckResourceAttr("pangolin_resource.test", "domain_id", "local"),
					resource.TestCheckResourceAttrSet("pangolin_resource.test", "id"),
					resource.TestCheckResourceAttrSet("pangolin_resource.test", "nice_id"),
					resource.TestCheckResourceAttr("pangolin_resource.test", "enabled", "true"),
				),
			},
			{
				// Update and Read testing
				Config: testAccResourceConfigUpdated(),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("pangolin_resource.test", "name", "test-http-resource-updated"),
					resource.TestCheckResourceAttr("pangolin_resource.test", "ssl", "true"),
					resource.TestCheckResourceAttr("pangolin_resource.test", "sticky_session", "true"),
					resource.TestCheckResourceAttr("pangolin_resource.test", "block_access", "false"),
					resource.TestCheckResourceAttr("pangolin_resource.test", "sso", "false"),
				),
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
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("pangolin_resource.test", "name", "test-tcp-resource"),
					resource.TestCheckResourceAttr("pangolin_resource.test", "mode", "tcp"),
					resource.TestCheckResourceAttr("pangolin_resource.test", "proxy_port", "8080"),
					resource.TestCheckResourceAttr("pangolin_resource.test", "proxy_protocol", "false"),
					resource.TestCheckResourceAttr("pangolin_resource.test", "enabled", "true"),
				),
			},
			{
				// Update and Read testing
				Config: testAccResourceConfigTCPNonHTTPUpdated(9090),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("pangolin_resource.test", "proxy_port", "9090"),
					resource.TestCheckResourceAttr("pangolin_resource.test", "proxy_protocol", "true"),
					resource.TestCheckResourceAttr("pangolin_resource.test", "proxy_protocol_version", "2"),
				),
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
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("pangolin_resource.test", "name", "test-udp-resource"),
					resource.TestCheckResourceAttr("pangolin_resource.test", "mode", "udp"),
					resource.TestCheckResourceAttr("pangolin_resource.test", "proxy_port", "8081"),
					resource.TestCheckResourceAttr("pangolin_resource.test", "proxy_protocol", "false"),
					resource.TestCheckResourceAttr("pangolin_resource.test", "enabled", "true"),
				),
			},
			{
				// Update and Read testing
				Config: testAccResourceConfigUDPNonHTTPUpdated(9091),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("pangolin_resource.test", "mode", "udp"),
					resource.TestCheckResourceAttr("pangolin_resource.test", "proxy_port", "9091"),
				),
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
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("pangolin_resource.test", "sso", "true"),
					resource.TestCheckResourceAttr("pangolin_resource.test", "name", "test-roles-resource"),
					resource.TestCheckResourceAttr("pangolin_resource.test", "roles.#", "1"),
				),
			},
			{
				// Update and Read testing
				Config: testAccResourceConfigWithRolesUpdated(),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("pangolin_resource.test", "sso", "true"),
					resource.TestCheckResourceAttr("pangolin_resource.test", "name", "test-roles-resource-updated"),
					resource.TestCheckResourceAttr("pangolin_resource.test", "roles.#", "0"),
				),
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
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("pangolin_resource.test", "headers.#", "2"),
					resource.TestCheckTypeSetElemNestedAttrs("pangolin_resource.test", "headers.*", map[string]string{
						"name":  "X-Custom-Header",
						"value": "custom-value",
					}),
				),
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
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("pangolin_resource.test", "name", "test-ssh-resource"),
					resource.TestCheckResourceAttr("pangolin_resource.test", "mode", "ssh"),
					resource.TestCheckResourceAttr("pangolin_resource.test", "domain_id", "local"),
					resource.TestCheckResourceAttr("pangolin_resource.test", "subdomain", "test-ssh"),
					resource.TestCheckResourceAttrSet("pangolin_resource.test", "id"),
					resource.TestCheckResourceAttrSet("pangolin_resource.test", "nice_id"),
					resource.TestCheckResourceAttr("pangolin_resource.test", "enabled", "true"),
				),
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
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("pangolin_resource.test", "name", "test-rdp-resource"),
					resource.TestCheckResourceAttr("pangolin_resource.test", "mode", "rdp"),
					resource.TestCheckResourceAttr("pangolin_resource.test", "domain_id", "local"),
					resource.TestCheckResourceAttr("pangolin_resource.test", "subdomain", "test-rdp"),
					resource.TestCheckResourceAttrSet("pangolin_resource.test", "id"),
					resource.TestCheckResourceAttrSet("pangolin_resource.test", "nice_id"),
					resource.TestCheckResourceAttr("pangolin_resource.test", "enabled", "true"),
				),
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
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("pangolin_resource.test", "name", "test-vnc-resource"),
					resource.TestCheckResourceAttr("pangolin_resource.test", "mode", "vnc"),
					resource.TestCheckResourceAttr("pangolin_resource.test", "domain_id", "local"),
					resource.TestCheckResourceAttr("pangolin_resource.test", "subdomain", "test-vnc"),
					resource.TestCheckResourceAttrSet("pangolin_resource.test", "id"),
					resource.TestCheckResourceAttrSet("pangolin_resource.test", "nice_id"),
					resource.TestCheckResourceAttr("pangolin_resource.test", "enabled", "true"),
				),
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
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("pangolin_resource.test", "name", "test-inference-resource"),
					resource.TestCheckResourceAttr("pangolin_resource.test", "mode", "inference"),
					resource.TestCheckResourceAttr("pangolin_resource.test", "domain_id", "local"),
					resource.TestCheckResourceAttr("pangolin_resource.test", "subdomain", "test-inference"),
					resource.TestCheckResourceAttrSet("pangolin_resource.test", "id"),
					resource.TestCheckResourceAttrSet("pangolin_resource.test", "nice_id"),
					resource.TestCheckResourceAttr("pangolin_resource.test", "enabled", "true"),
				),
			},
		},
	})
}

// testAccResourceDisappearsChecks asserts the resource's core attributes. The
// out-of-band delete is added only by the step that expects a non-empty plan
// afterwards.
func testAccResourceDisappearsChecks() resource.TestCheckFunc {
	return resource.ComposeAggregateTestCheckFunc(
		resource.TestCheckResourceAttr("pangolin_resource.test", "name", "test-disappears-resource"),
		resource.TestCheckResourceAttr("pangolin_resource.test", "mode", "http"),
		resource.TestCheckResourceAttr("pangolin_resource.test", "subdomain", "test-disappears"),
		resource.TestCheckResourceAttr("pangolin_resource.test", "domain_id", "local"),
		resource.TestCheckResourceAttrSet("pangolin_resource.test", "id"),
	)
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
				// The out-of-band delete during Check makes this step's final
				// plan non-empty: the resource must be recreated. Disappears
				// scenario: https://developer.hashicorp.com/terraform/plugin/testing/testing-patterns#disappears-scenario
				Config: testAccResourceConfigDisappears(),
				Check: resource.ComposeAggregateTestCheckFunc(
					testAccResourceDisappearsChecks(),
					testAccDeleteOutOfBand("pangolin_resource", "pangolin_resource.test", testAccDeleteResourceOutOfBand),
				),
				ExpectNonEmptyPlan: true,
			},
			{
				// Recreate the resource the out-of-band delete removed.
				Config: testAccResourceConfigDisappears(),
				Check:  testAccResourceDisappearsChecks(),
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
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("pangolin_resource.test", "email_whitelist_enabled", "true"),
					resource.TestCheckResourceAttr("pangolin_resource.test", "email_whitelist.#", "2"),
					resource.TestCheckTypeSetElemAttr("pangolin_resource.test", "email_whitelist.*", "test@example.com"),
					resource.TestCheckTypeSetElemAttr("pangolin_resource.test", "email_whitelist.*", "admin@example.com"),
				),
			},
			{
				// Update and Read testing
				Config: testAccResourceConfigWithEmailWhitelistUpdated(),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("pangolin_resource.test", "email_whitelist.#", "1"),
					resource.TestCheckTypeSetElemAttr("pangolin_resource.test", "email_whitelist.*", "admin@example.com"),
				),
			},
		},
	})
}
