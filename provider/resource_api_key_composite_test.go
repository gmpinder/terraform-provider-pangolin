package provider

import (
	"context"
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/gmpinder/terraform-provider-pangolin/internal/client"
	"github.com/hashicorp/terraform-plugin-testing/compare"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
	"github.com/hashicorp/terraform-plugin-testing/tfversion"
)

// This file covers the composite bearer token contract for
// pangolin_api_key: the server authenticates Integration API requests with
// the composite "<apiKeyId>.<secret>" bearer token — its verifyApiKey
// middleware splits the Bearer token on "."
// (server/middlewares/integration/verifyApiKey.ts:25), looks the first half
// up as the apiKeyId, and argon2-verifies the second half via verifyPassword
// (server/auth/password.ts:3-14, @node-rs/argon2) — so the api_key attribute
// recorded at create must be that composite, never the bare secret half the
// create endpoint also returns as a separate wire field. A bare secret
// authenticates nothing: every Integration API call answers 401 "Invalid API
// key". The fixture token is itself a composite, which is why the suite
// never caught the bare-secret recording.
//
// The contract these tests pin:
//
//   - Create records the composite in api_key (TestAccApiKey_CompositeBearerAuthenticate
//     proves it authenticates; TestAccApiKey_Basic in resource_api_key_test.go
//     asserts the shape on the inert create step).
//   - The recorded bearer is stable across repeated refreshes
//     (TestAccApiKey_CompositeBearerAuthenticate's second step).
//   - Read self-heals pre-fix bare-secret state via a normalization helper
//     (TestNormalizeApiKeyBearerToken; the harness cannot inject a bare
//     secret into state mid-test, so the acceptance route is inexpressible
//     and the unit test is the honest coverage).
//
// Harness limitation — do NOT re-add a two-provider bootstrap acceptance test
// (e.g. an end-to-end run of examples/resources/pangolin_api_key/
// resource_bootstrap.tf, which stays as documentation of the
// developer-verified production pattern).
// terraform-plugin-testing's reattach mode maps one provider address to one
// in-process provider server — a single unix socket for the TF_REATTACH
// config — and terraform-plugin-framework v1.19.0 stores the configure
// response in a single server-level slot (internal/fwserver/
// server_configureprovider.go: `s.ResourceConfigureData = resp.ResourceData`).
// The protocol's ConfigureProvider_Request carries no provider-config
// identifier (terraform-plugin-go v0.31.0 tfprotov6/internal/tfplugin6/
// tfplugin6.pb.go ConfigureProvider_Request: only TerraformVersion, Config,
// ClientCapabilities), so with two `provider "pangolin"` blocks (default root
// plus an aliased ops config) the second ConfigureProvider overwrites the
// first, and every later resource operation — including deletes the HCL binds
// to the default config — executes with the last-configured client. Observed
// symptom (TF_LOG=trace, 2026-12-15): the role delete through the minted ops
// key succeeded while the api key delete, bound to the default/root config,
// answered 403 "Key does not have root access" (key routes are root-gated, so
// a single-config minted-key-only variant can never delete the key either).
// Real terraform/tofu with a real provider binary does not share one server
// across configs, so the production pattern works; the harness simply cannot
// model two configurations of the same provider. The minted-key-authenticates
// contract is covered at client level by
// TestAccApiKey_CompositeBearerAuthenticate instead.

// apiKeyCompositeBearerCheck asserts the state-recorded api_key is the
// composite bearer token "<apiKeyId>.<secret>": exactly one dot, and the part
// before the dot equals the resource's id attribute. With a probe set it
// additionally proves the recorded bearer authenticates by handing it to a
// fresh Integration API client — never the fixture token — and issuing one
// granted call. The secret half is never echoed into the error text; only the
// shape and the (non-secret) apiKeyId half are reported.
type apiKeyCompositeBearerCheck struct {
	resource string
	probe    func(ctx context.Context, bearer string) error
}

func (c apiKeyCompositeBearerCheck) CheckState(ctx context.Context, req statecheck.CheckStateRequest, resp *statecheck.CheckStateResponse) {
	r, err := stateResourceAtAddress(req.State, c.resource)
	if err != nil {
		resp.Error = fmt.Errorf("looking up %q in state: %w", c.resource, err)
		return
	}

	id, ok := stateAttributeValueToString(r.AttributeValues["id"])
	if !ok || id == "" {
		resp.Error = fmt.Errorf("%q has no non-empty id attribute in the JSON state", c.resource)
		return
	}

	bearer, ok := stateAttributeValueToString(r.AttributeValues["api_key"])
	if !ok || bearer == "" {
		resp.Error = fmt.Errorf("%q has no non-empty api_key attribute in the JSON state", c.resource)
		return
	}

	if dots := strings.Count(bearer, "."); dots != 1 {
		resp.Error = fmt.Errorf("%q's api_key is not the composite <apiKeyId>.<secret> form: expected exactly one dot, found %d", c.resource, dots)
		return
	}

	idPart, secretPart, _ := strings.Cut(bearer, ".")
	if idPart != id {
		resp.Error = fmt.Errorf("%q's api_key carries id %q before the dot, but the resource id is %q", c.resource, idPart, id)
		return
	}

	if secretPart == "" {
		resp.Error = fmt.Errorf("%q's api_key has an empty secret half", c.resource)
		return
	}

	if c.probe != nil {
		if err := c.probe(ctx, bearer); err != nil {
			resp.Error = fmt.Errorf("%q's api_key did not authenticate against the Integration API: %w", c.resource, err)
			return
		}
	}
}

// testAccCheckApiKeyCompositeBearer asserts the recorded api_key is the
// composite bearer "<apiKeyId>.<secret>" whose apiKeyId half equals the
// resource's id.
func testAccCheckApiKeyCompositeBearer(resourceName string) statecheck.StateCheck {
	return apiKeyCompositeBearerCheck{resource: resourceName}
}

// testAccCheckApiKeyBearerAuthenticates asserts the composite shape and then
// proves the recorded bearer works: it builds a client from the state-recorded
// api_key — never the fixture token — and lists the org's sites. GET
// /org/{org}/sites is gated on the listSites action, so the fixture must
// grant the key listSites; a bare-secret bearer would answer 401 "Invalid
// API key" here instead of 200.
func testAccCheckApiKeyBearerAuthenticates(resourceName string) statecheck.StateCheck {
	return apiKeyCompositeBearerCheck{
		resource: resourceName,
		probe: func(ctx context.Context, bearer string) error {
			_, err := client.NewClient(testURL, bearer).ListSites(ctx, testOrgID)
			return err
		},
	}
}

// apiKeyBearerStableCheck pins the state-recorded api_key across the test's
// steps: the first invocation records the bearer into recorded, later
// invocations fail when it changed. It replaces compare.ValuesSame for the
// secret attribute because ValuesSame's "expected values to be the same, but
// they differ: %v != %v" message prints both values, echoing the composite
// secret into test output on exactly the instability this check exists to
// catch; this check's failure message names neither value.
type apiKeyBearerStableCheck struct {
	resource string
	recorded *string
}

func (c apiKeyBearerStableCheck) CheckState(ctx context.Context, req statecheck.CheckStateRequest, resp *statecheck.CheckStateResponse) {
	r, err := stateResourceAtAddress(req.State, c.resource)
	if err != nil {
		resp.Error = fmt.Errorf("looking up %q in state: %w", c.resource, err)
		return
	}

	bearer, ok := stateAttributeValueToString(r.AttributeValues["api_key"])
	if !ok || bearer == "" {
		resp.Error = fmt.Errorf("%q has no non-empty api_key attribute in the JSON state", c.resource)
		return
	}

	// An empty recorded value means no invocation has run yet: the guard
	// above rejects empty bearers, so a recorded bearer is never empty.
	if *c.recorded == "" {
		*c.recorded = bearer
		return
	}

	if bearer != *c.recorded {
		resp.Error = fmt.Errorf("recorded bearer changed across refreshes: %q's api_key differs from the value recorded in an earlier step", c.resource)
	}
}

// TestAccApiKey_CompositeBearerAuthenticate closes the create→use loop the
// bare-secret recording broke: the api_key recorded at create must be the
// composite bearer the server authenticates with, and it must work on its own.
// The check builds a client from the state-recorded value — never the fixture
// token — and lists the org's sites, an action the key is granted below. The
// second step re-applies the identical config so repeated refreshes must
// leave the recorded bearer unchanged, and both steps pin the apiKeyId so a
// silent recreate cannot pass.
func TestAccApiKey_CompositeBearerAuthenticate(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("Acceptance tests skipped unless env 'TF_ACC' set")
	}

	// The key name embeds a random token so parallel runs never share the
	// fixture identity.
	rName := testRandToken()
	name := fmt.Sprintf("Composite bearer key %s", rName)

	// keyID pins the apiKeyId across the steps: only the identical config
	// is re-applied, so a silent destroy+recreate fails the run.
	keyID := statecheck.CompareValue(compare.ValuesSame())

	// The bearer pin cannot use compare.ValuesSame: its failure message
	// prints both values, echoing the composite secret into test output on
	// exactly the instability this test exists to catch. recordedBearer
	// captures the bearer seen in the first step; the stability check fails
	// — without printing either value — when a later step sees a different
	// one, so a rewritten bearer fails the run.
	var recordedBearer string
	bearerStable := apiKeyBearerStableCheck{
		resource: "pangolin_api_key.test",
		recorded: &recordedBearer,
	}

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		// ExpectSensitiveValue needs terraform show -json to report the
		// sensitive flag, which 1.4.6 fixed.
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.SkipBelow(tfversion.Version1_4_6),
		},
		CheckDestroy: testAccCheckGoneAfterDestroy("pangolin_api_key", testAccCheckApiKeyGone),
		Steps: []resource.TestStep{
			{
				// listSites is granted so the bearer's own probe call is
				// authorized: GET /org/{org}/sites is gated on it.
				Config: testAccApiKeyConfigWithActions(name, []string{"listSites"}),
				ConfigStateChecks: []statecheck.StateCheck{
					keyID.AddStateValue("pangolin_api_key.test", tfjsonpath.New("id")),
					bearerStable,
					statecheck.ExpectKnownValue("pangolin_api_key.test", tfjsonpath.New("api_key"), knownvalue.NotNull()),
					statecheck.ExpectSensitiveValue("pangolin_api_key.test", tfjsonpath.New("api_key")),
					testAccCheckApiKeyBearerAuthenticates("pangolin_api_key.test"),
				},
			},
			{
				// Re-apply the identical config: Read must leave the
				// composite bearer untouched, stable across repeated
				// refreshes.
				Config: testAccApiKeyConfigWithActions(name, []string{"listSites"}),
				ConfigStateChecks: []statecheck.StateCheck{
					keyID.AddStateValue("pangolin_api_key.test", tfjsonpath.New("id")),
					bearerStable,
					testAccCheckApiKeyCompositeBearer("pangolin_api_key.test"),
				},
			},
		},
	})
}

// TestNormalizeApiKeyBearerToken unit-tests the Read-path normalization
// helper behind the self-heal: pre-fix state can hold the bare secret in
// api_key, and Read must normalize it to the composite "<apiKeyId>.<secret>"
// without replacing the key, while an already-composite value passes through
// untouched and an empty stored value (an imported key records null) stays
// empty. The harness cannot inject a bare secret into state mid-test, so
// this path has no acceptance-test route and is covered here instead.
func TestNormalizeApiKeyBearerToken(t *testing.T) {
	tests := []struct {
		name   string
		id     string
		stored string
		want   string
	}{
		{
			name:   "bare secret gains the apiKeyId prefix",
			id:     "abc123def456",
			stored: "supersecretvalue",
			want:   "abc123def456.supersecretvalue",
		},
		{
			name:   "already-composite value passes through untouched",
			id:     "abc123def456",
			stored: "abc123def456.supersecretvalue",
			want:   "abc123def456.supersecretvalue",
		},
		{
			name:   "composite value with a different prefix passes through untouched",
			id:     "abc123def456",
			stored: "other999.supersecretvalue",
			want:   "other999.supersecretvalue",
		},
		{
			name:   "empty stored value passes through for the null case",
			id:     "abc123def456",
			stored: "",
			want:   "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := normalizeApiKeyBearerToken(tt.id, tt.stored); got != tt.want {
				t.Errorf("normalizeApiKeyBearerToken(%q, %q) = %q, want %q", tt.id, tt.stored, got, tt.want)
			}
		})
	}
}
