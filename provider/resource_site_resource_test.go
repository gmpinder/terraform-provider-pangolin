package provider

import (
	"context"
	"fmt"
	"os"
	"regexp"
	"strconv"
	"testing"

	"github.com/gmpinder/terraform-provider-pangolin/internal/client"
	tfjson "github.com/hashicorp/terraform-json"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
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

// TestAccSiteResource_Inference pins inference mode support on a site
// resource: an inference-mode resource creates and reads back without
// site_ids or destination — the server serves them directly — while host and
// cidr resources still require both. The validation steps expect
// provider-side diagnostics containing "site_ids is required" /
// "destination is required"; plan-time validation is the expectation, but
// ExpectError matches an apply-time gate too. The host fixtures stay valid
// apart from the one missing attribute, so each step fails on exactly one
// violation.
func TestAccSiteResource_Inference(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("Acceptance tests skipped unless env 'TF_ACC' set")
	}

	// The fixture identities embed a random token so parallel runs never
	// share the site, name, or destination.
	rName := testRandToken()
	siteName := fmt.Sprintf("test-%s", rName)
	name := fmt.Sprintf("test-inference-sr-%s", rName)
	destination := fmt.Sprintf("app-%s.internal", rName)

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckGoneAfterDestroy("pangolin_site_resource", testAccCheckSiteResourceGone),
		Steps: []resource.TestStep{
			{
				// Create and Read testing: an inference-mode site
				// resource needs neither site_ids nor destination.
				// disable_icmp and tcp_port_range_string are
				// server-controlled for inference mode — the server
				// forces disableIcmp=true and
				// tcpPortRangeString="443,80" regardless of what the
				// config carries — so the pins below record the
				// coerced values Read reflects.
				Config: testAccSiteResourceConfigInference(name),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("pangolin_site_resource.test", tfjsonpath.New("name"), knownvalue.StringExact(name)),
					statecheck.ExpectKnownValue("pangolin_site_resource.test", tfjsonpath.New("mode"), knownvalue.StringExact("inference")),
					statecheck.ExpectKnownValue("pangolin_site_resource.test", tfjsonpath.New("disable_icmp"), knownvalue.Bool(true)),
					statecheck.ExpectKnownValue("pangolin_site_resource.test", tfjsonpath.New("tcp_port_range_string"), knownvalue.StringExact("443,80")),
					statecheck.ExpectKnownValue("pangolin_site_resource.test", tfjsonpath.New("id"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue("pangolin_site_resource.test", tfjsonpath.New("nice_id"), knownvalue.NotNull()),
				},
			},
			{
				// Mode-conditional validation: a host-mode resource
				// with a destination but no site_ids must fail.
				Config:      testAccSiteResourceConfigHostMissingSiteIDs(name, destination),
				ExpectError: regexp.MustCompile(`site_ids is required`),
			},
			{
				// ...and a host-mode resource with a real site but no
				// destination must fail likewise.
				Config:      testAccSiteResourceConfigHostMissingDestination(siteName, name),
				ExpectError: regexp.MustCompile(`destination is required`),
			},
		},
	})
}

// TestAccSiteResource_InferenceAiProviders pins the ai_providers attribute on
// an inference-mode site resource: the example's inherit entry converges, an
// added entry updates in place without a replacement, and an out-of-band
// detach via SetSiteResourceAiProviders shows up in the refresh. The signed-
// off site example pins inherit entries only; select and disabled site
// attachments are deliberately not asserted. Membership is pinned
// order-independently through the ai_providers set check shared with
// resource_ai_attributes_test.go.
func TestAccSiteResource_InferenceAiProviders(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("Acceptance tests skipped unless env 'TF_ACC' set")
	}

	// The fixture identities embed a random token so parallel runs never
	// share them.
	rName := testRandToken()
	name := fmt.Sprintf("test-inference-ai-sr-%s", rName)
	providerName := fmt.Sprintf("Test Inference SR AI Provider %s", rName)
	secondProviderName := fmt.Sprintf("Test Inference SR Second AI Provider %s", rName)
	apiKey := fmt.Sprintf("sk-inference-sr-%s", rName)

	singleEntry := []statecheck.StateCheck{
		statecheck.ExpectKnownValue("pangolin_site_resource.test", tfjsonpath.New("mode"), knownvalue.StringExact("inference")),
		statecheck.ExpectKnownValue("pangolin_site_resource.test", tfjsonpath.New("ai_providers"), knownvalue.SetSizeExact(1)),
		// Set semantics: the server's list order is unrelated to the
		// config order, so the membership check resolves the sibling
		// provider id from state instead of pinning a slice index.
		testAccCheckAiProvidersSet("pangolin_site_resource.test",
			aiProviderEntry("pangolin_ai_provider.test", "inherit", true),
		),
	}
	twoEntries := []statecheck.StateCheck{
		statecheck.ExpectKnownValue("pangolin_site_resource.test", tfjsonpath.New("ai_providers"), knownvalue.SetSizeExact(2)),
		testAccCheckAiProvidersSet("pangolin_site_resource.test",
			aiProviderEntry("pangolin_ai_provider.test", "inherit", true),
			aiProviderEntry("pangolin_ai_provider.second", "inherit", true),
		),
	}

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckGoneAfterDestroy("pangolin_site_resource", testAccCheckSiteResourceGone),
		Steps: []resource.TestStep{
			{
				// Create and Read testing: the example's single
				// inherit entry. Both provider fixtures are declared
				// from the start; only the first is attached.
				Config:            testAccSiteResourceConfigInferenceAiProviders(name, providerName, secondProviderName, apiKey),
				ConfigStateChecks: singleEntry,
			},
			{
				// Update and Read testing: add a second inherit
				// entry in place. The attribute must not force a
				// replacement — an inference site resource carries no
				// site_ids, so nothing else in the config can trigger
				// the RequiresReplace rule either.
				Config: testAccSiteResourceConfigInferenceAiProvidersUpdated(name, providerName, secondProviderName, apiKey),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("pangolin_site_resource.test", plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: twoEntries,
			},
			{
				// Drift: a non-Terraform actor re-sets the attachment
				// list without the second provider via
				// SetSiteResourceAiProviders. The refresh must show
				// the attribute shrunk, so the refresh plan must be
				// non-empty (ExpectNonEmptyPlan asserts that).
				Config: testAccSiteResourceConfigInferenceAiProvidersUpdated(name, providerName, secondProviderName, apiKey),
				ConfigStateChecks: []statecheck.StateCheck{
					testAccAIOutOfBandStateCheck("pangolin_site_resource", "pangolin_site_resource.test", func(ctx context.Context, c *client.Client, siteResourceID int64, state *tfjson.State) error {
						return testAccDetachSiteResourceAiProviderOutOfBand(ctx, c, siteResourceID, state, "pangolin_ai_provider.second")
					}),
				},
				ExpectNonEmptyPlan: true,
			},
			{
				// Recovery: the same config must update in place and
				// restore both entries.
				Config: testAccSiteResourceConfigInferenceAiProvidersUpdated(name, providerName, secondProviderName, apiKey),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("pangolin_site_resource.test", plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: twoEntries,
			},
		},
	})
}

// testAccDetachSiteResourceAiProviderOutOfBand re-sets the site resource's
// attachment list without the provider held at providerAddr, keeping every
// surviving entry's access mode and enabled flag explicit so the detach does
// not also normalize them server-side. It mirrors the resource-side mutator
// in resource_ai_attributes_test.go against the site routes.
func testAccDetachSiteResourceAiProviderOutOfBand(ctx context.Context, c *client.Client, siteResourceID int64, state *tfjson.State, providerAddr string) error {
	providerID, err := stateResourceIntAttribute(state, providerAddr, "id")
	if err != nil {
		return err
	}

	providers, err := c.ListSiteResourceAiProviders(ctx, siteResourceID)
	if err != nil {
		return fmt.Errorf("GET /site-resource/%d/ai-providers: %w", siteResourceID, err)
	}

	kept := make([]client.ResourceAiProviderAttachment, 0, len(providers))
	for _, provider := range providers {
		if provider.ProviderID == providerID {
			continue
		}
		kept = append(kept, client.ResourceAiProviderAttachment{
			ProviderID: provider.ProviderID,
			AccessMode: stringPtr(provider.AccessMode),
			Enabled:    boolPtr(provider.Enabled),
		})
	}

	if err := c.SetSiteResourceAiProviders(ctx, siteResourceID, kept); err != nil {
		return fmt.Errorf("POST /site-resource/%d/ai-providers detaching provider %d out-of-band: %w", siteResourceID, providerID, err)
	}

	return nil
}

// testAccSiteResourceConfigInference is the example's shape: an
// inference-mode site resource with neither site_ids nor destination.
// disable_icmp and tcp_port_range_string are deliberately omitted: the
// server forces them for inference mode (disableIcmp=true and
// tcpPortRangeString="443,80"), so the config can never express the
// converged values itself.
func testAccSiteResourceConfigInference(name string) string {
	return fmt.Sprintf(`
provider "pangolin" {
	base_url = %[1]q
	token    = %[2]q
}

resource "pangolin_site_resource" "test" {
	org_id = %[3]q
	name   = %[4]q
	mode   = "inference"
}
`, testURL, testToken, testOrgID, name)
}

// testAccSiteResourceConfigHostMissingSiteIDs is a host-mode resource with a
// destination but no site_ids: mode-conditional validation must reject it.
func testAccSiteResourceConfigHostMissingSiteIDs(name, destination string) string {
	return fmt.Sprintf(`
provider "pangolin" {
	base_url = %[1]q
	token    = %[2]q
}

resource "pangolin_site_resource" "test" {
	org_id      = %[3]q
	name        = %[4]q
	mode        = "host"
	destination = %[5]q
}
`, testURL, testToken, testOrgID, name, destination)
}

// testAccSiteResourceConfigHostMissingDestination is a host-mode resource
// with a real site but no destination: mode-conditional validation must
// reject it.
func testAccSiteResourceConfigHostMissingDestination(siteName, name string) string {
	return fmt.Sprintf(`
provider "pangolin" {
	base_url = %[1]q
	token    = %[2]q
}

resource "pangolin_site" "test" {
	name   = %[4]q
	org_id = %[3]q
}

resource "pangolin_site_resource" "test" {
	org_id   = %[3]q
	site_ids = [pangolin_site.test.id]
	name     = %[5]q
	mode     = "host"
}
`, testURL, testToken, testOrgID, siteName, name)
}

// testAccSiteResourceConfigInferenceAiProviders declares both provider
// fixtures but attaches only the first, the example's single inherit entry.
func testAccSiteResourceConfigInferenceAiProviders(name, providerName, secondProviderName, apiKey string) string {
	return fmt.Sprintf(`
provider "pangolin" {
	base_url = %[1]q
	token    = %[2]q
}

resource "pangolin_ai_provider" "test" {
	org_id       = %[3]q
	name         = %[4]q
	type         = "openai"
	api_key      = %[5]q
	upstream_url = "https://api.openai.com/v1"
	enabled      = true
}

resource "pangolin_ai_provider" "second" {
	org_id       = %[3]q
	name         = %[6]q
	type         = "openai"
	api_key      = %[5]q
	upstream_url = "https://api.openai.com/v1"
	enabled      = true
}

resource "pangolin_site_resource" "test" {
	org_id = %[3]q
	name   = %[7]q
	mode   = "inference"

	ai_providers = [
		{
			provider_id = pangolin_ai_provider.test.id
		},
	]
}
`, testURL, testToken, testOrgID, providerName, apiKey, secondProviderName, name)
}

// testAccSiteResourceConfigInferenceAiProvidersUpdated attaches both
// fixtures as inherit entries.
func testAccSiteResourceConfigInferenceAiProvidersUpdated(name, providerName, secondProviderName, apiKey string) string {
	return fmt.Sprintf(`
provider "pangolin" {
	base_url = %[1]q
	token    = %[2]q
}

resource "pangolin_ai_provider" "test" {
	org_id       = %[3]q
	name         = %[4]q
	type         = "openai"
	api_key      = %[5]q
	upstream_url = "https://api.openai.com/v1"
	enabled      = true
}

resource "pangolin_ai_provider" "second" {
	org_id       = %[3]q
	name         = %[6]q
	type         = "openai"
	api_key      = %[5]q
	upstream_url = "https://api.openai.com/v1"
	enabled      = true
}

resource "pangolin_site_resource" "test" {
	org_id = %[3]q
	name   = %[7]q
	mode   = "inference"

	ai_providers = [
		{
			provider_id = pangolin_ai_provider.test.id
		},
		{
			provider_id = pangolin_ai_provider.second.id
		},
	]
}
`, testURL, testToken, testOrgID, providerName, apiKey, secondProviderName, name)
}
