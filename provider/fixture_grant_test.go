// This file maintains the AI gateway grant on the fixture Integration API
// key and asserts that the grant is present. It serves two roles:
//
//   - TestFixtureKeyHasAiActions is the always-run invariant. Gated on TF_ACC
//     exactly like the rest of the acceptance suite, it reads the fixture
//     key's granted actions and fails when any of the fixtureAiActionIDs is
//     missing. A gold fixture re-seeded without the grant then fails the
//     suite here, in seconds, with the repair recipe below instead of
//     leaving the downstream AI tests to answer a wall of 403 "Key does not
//     have permission perform this action" (13 of them on 2026-12-10). It
//     only ever reads the fixture key; it never mutates the stack.
//
//   - TestFixtureGrantAiActions is the opt-in repair utility. Gated on
//     PANGOLIN_FIXTURE_GRANT=1, it re-applies the grant when the invariant
//     test fails (or when an operator chooses to) and proves the grant took
//     effect with a probe AI provider. It mutates the running stack, so it
//     never runs unbidden.
//
// Context: the gold fixture database predated the AI gateway, so the
// Integration API key the acceptance fixtures authenticate with had no AI
// rows in apiKeyActions. The Pangolin server's integration middleware
// (server/middlewares/integration/verifyApiKeyHasAction.ts) then rejected
// every AI Integration API call with
//
//	403 "Key does not have permission perform this action"
//
// and it did not exempt root keys. To repair a stack whose gold fixture lost
// the grant, run against the running test stack (make test-env-up)
//
//	make test-acc-one TEST=TestFixtureGrantAiActions PANGOLIN_FIXTURE_GRANT=1
//
// (command-line make variables reach the recipe environment), then persist
// the repaired state into the gold fixture with
//
//	make test-save-gold
//
// The utility is additive and safe to re-run: it POSTs the union of the key's
// current actions and the AI actions, and it always deletes the probe
// provider it creates to prove the grant took effect.
//
// If the fixture key is a root key (the gold fixture's testToken is one), the
// Integration API org listing hides it, so both roles fall back to the
// dashboard session API: they log in as the fixture admin over the session
// cookie and read or grant the actions through the root-key endpoints GET
// /api-keys, GET /api-key/:apiKeyId/actions, and POST /api-key/:apiKeyId/
// actions (upstream server/routers/external.ts:1393-1409). No UI interaction
// is involved on either path.
package provider

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"os"
	"strings"
	"testing"
)

// fixtureSessionPort is the dashboard port the test stack maps the container
// to; the session API routers mount there under the /api/v1 prefix
// (upstream server/apiServer.ts:31 and :110-111).
const fixtureSessionPort = "3000"

// fixtureAiActionIDs are the AI gateway Integration API actions from the
// pinned upstream server/auth/actions.ts:53-54 and 201-220.
var fixtureAiActionIDs = []string{
	"createAiProvider",
	"deleteAiProvider",
	"getAiProvider",
	"listAiProviders",
	"updateAiProvider",
	"createAiModel",
	"deleteAiModel",
	"getAiModel",
	"listAiModels",
	"updateAiModel",
	"createAiBudget",
	"deleteAiBudget",
	"getAiBudget",
	"listAiBudgets",
	"updateAiBudget",
	"createVirtualApiKey",
	"deleteVirtualApiKey",
	"getVirtualApiKey",
	"listVirtualApiKeys",
	"updateVirtualApiKey",
	"listResourceAiModels",
	"setResourceAiModels",
}

// fixtureEnvelope mirrors the {data,success,error,message,status} wrapper
// every Integration API response carries. Data stays raw so each call site
// decodes only the shape it expects.
type fixtureEnvelope struct {
	Data    json.RawMessage `json:"data"`
	Success bool            `json:"success"`
	Error   bool            `json:"error"`
	Message string          `json:"message"`
	Status  int             `json:"status"`
}

// fixtureCSRFValue is the static same-origin marker required by
// server/middlewares/csrfProtection.ts: every non-GET request must carry the
// header "x-csrf-token: x-csrf-protection" (GETs are exempt but harmless with
// it).
const fixtureCSRFValue = "x-csrf-protection"

// fixtureSessionHeaders are carried on every dashboard session API request.
var fixtureSessionHeaders = http.Header{"X-Csrf-Token": {fixtureCSRFValue}}

// fixtureRequest issues one API request against an absolute URL, fails the
// test on any transport, HTTP, or envelope error, and returns the unwrapped
// envelope data. A non-empty bearer is sent as an Authorization header;
// headers carries extra request headers (nil when none); a nil body means no
// request body is sent.
func fixtureRequest(t *testing.T, client *http.Client, fullURL, method, bearer string, headers http.Header, body any) json.RawMessage {
	t.Helper()

	var reader io.Reader
	if body != nil {
		encoded, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("marshalling %s %s body: %v", method, fullURL, err)
		}
		reader = bytes.NewReader(encoded)
	}

	req, err := http.NewRequestWithContext(t.Context(), method, fullURL, reader)
	if err != nil {
		t.Fatalf("building %s %s request: %v", method, fullURL, err)
	}
	if bearer != "" {
		req.Header.Set("Authorization", "Bearer "+bearer)
	}
	for key, values := range headers {
		for _, value := range values {
			req.Header.Add(key, value)
		}
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("%s %s: %v", method, fullURL, err)
	}
	defer func() { _ = resp.Body.Close() }()

	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("reading %s %s response: %v", method, fullURL, err)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		t.Fatalf("%s %s answered %s: %s", method, fullURL, resp.Status, string(raw))
	}

	var env fixtureEnvelope
	if err := json.Unmarshal(raw, &env); err != nil {
		t.Fatalf("%s %s returned an unreadable envelope: %v: %s", method, fullURL, err, string(raw))
	}
	if env.Error || !env.Success {
		t.Fatalf("%s %s failed (status %d): %s", method, fullURL, env.Status, env.Message)
	}
	return env.Data
}

// fixtureDo issues one Integration API request with the fixture credentials.
func fixtureDo(t *testing.T, method, path string, body any) json.RawMessage {
	t.Helper()
	return fixtureRequest(t, http.DefaultClient, testURL+path, method, testToken, nil, body)
}

// fixtureSessionBaseURL derives the dashboard session API base from testURL's
// host, keeping only the hostname: the session routers answer on the
// dashboard port under /api/v1 (server/apiServer.ts:31).
func fixtureSessionBaseURL(t *testing.T) string {
	t.Helper()

	u, err := url.Parse(testURL)
	if err != nil || u.Hostname() == "" {
		t.Fatalf("deriving dashboard host from %q: %v", testURL, err)
	}
	return fmt.Sprintf("http://%s:%s/api/v1", u.Hostname(), fixtureSessionPort)
}

// fixtureSessionLogin logs the fixture admin in via the dashboard auth router
// and returns an http.Client carrying the resulting session cookie. The login
// body shape is {email, password} (server/routers/auth/login.ts:27-32) and a
// success answers 2xx with a Set-Cookie session header (:261). authRouter
// registers POST "/login" behind the "/auth" mount
// (server/routers/external.ts:2046 and :2084); the bare "/login" is tried
// second in case the running image predates that mount.
func fixtureSessionLogin(t *testing.T) *http.Client {
	t.Helper()

	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatalf("creating session cookie jar: %v", err)
	}
	client := &http.Client{Jar: jar}

	encoded, err := json.Marshal(map[string]string{"email": testEmail, "password": testPassword})
	if err != nil {
		t.Fatalf("marshalling login body: %v", err)
	}

	var lastStatus, lastBody string
	for _, loginPath := range []string{"/auth/login", "/login"} {
		req, err := http.NewRequestWithContext(t.Context(), http.MethodPost, fixtureSessionBaseURL(t)+loginPath, bytes.NewReader(encoded))
		if err != nil {
			t.Fatalf("building login request: %v", err)
		}
		req.Header.Set("Content-Type", "application/json")
		// csrfProtection.ts rejects every non-GET without this header.
		req.Header.Set("X-Csrf-Token", fixtureCSRFValue)

		resp, err := client.Do(req)
		if err != nil {
			t.Fatalf("POST %s: %v", loginPath, err)
		}
		raw, readErr := io.ReadAll(resp.Body)
		_ = resp.Body.Close()
		if readErr != nil {
			t.Fatalf("reading login response: %v", readErr)
		}
		if resp.StatusCode >= 200 && resp.StatusCode < 300 && len(resp.Header.Values("Set-Cookie")) > 0 {
			t.Logf("dashboard session login via POST %s succeeded", loginPath)
			return client
		}
		lastStatus, lastBody = resp.Status, string(raw)
	}
	t.Fatalf("dashboard session login as %s failed: %s %s", testEmail, lastStatus, lastBody)
	return nil
}

// fixtureSessionDo issues one dashboard session API request with the logged-in
// client (cookie auth, no Bearer), carrying the static CSRF header on every
// method. The response carries the same {data,success,error,message} envelope
// as the Integration API.
func fixtureSessionDo(t *testing.T, client *http.Client, method, sessionPath string, body any) json.RawMessage {
	t.Helper()
	return fixtureRequest(t, client, fixtureSessionBaseURL(t)+sessionPath, method, "", fixtureSessionHeaders, body)
}

// fixtureApiKey is the one API key listing shape the utility needs.
type fixtureApiKey struct {
	APIKeyID  string `json:"apiKeyId"`
	OrgID     string `json:"orgId"`
	Name      string `json:"name"`
	LastChars string `json:"lastChars"`
}

// fixtureListApiKeys lists the organization's Integration API keys. The
// endpoint is GET /org/{orgId}/api-keys with limit/offset paging (openapi.yaml
// /org/{orgId}/api-keys); the fixture org never holds a second page.
func fixtureListApiKeys(t *testing.T) []fixtureApiKey {
	t.Helper()

	var out struct {
		APIKeys []fixtureApiKey `json:"apiKeys"`
	}
	data := fixtureDo(t, http.MethodGet, fmt.Sprintf("/org/%s/api-keys?limit=1000&offset=0", testOrgID), nil)
	if err := json.Unmarshal(data, &out); err != nil {
		t.Fatalf("decoding API key list: %v", err)
	}
	return out.APIKeys
}

// fixtureListApiKeyActions reads the action ids currently granted to an API
// key via GET /org/{orgId}/api-key/{apiKeyId}/actions.
func fixtureListApiKeyActions(t *testing.T, apiKeyID string) []string {
	t.Helper()

	var out struct {
		Actions []struct {
			ActionID string `json:"actionId"`
		} `json:"actions"`
	}
	data := fixtureDo(t, http.MethodGet, fmt.Sprintf("/org/%s/api-key/%s/actions?limit=1000&offset=0", testOrgID, apiKeyID), nil)
	if err := json.Unmarshal(data, &out); err != nil {
		t.Fatalf("decoding action list for key %s: %v", apiKeyID, err)
	}

	ids := make([]string, 0, len(out.Actions))
	for _, action := range out.Actions {
		ids = append(ids, action.ActionID)
	}
	return ids
}

// fixtureSetApiKeyActions POSTs the full desired action set for a key. The
// endpoint replaces the key's actions with the posted set, so callers pass
// the union of existing and wanted ids to stay additive. The checked-in
// openapi.yaml caps actionIds at one item, but the running server accepts any
// non-empty array (server/routers/apiKeys/setApiKeyActions.ts validates with
// the zod equivalent of z.tuple([z.string()], z.string())).
func fixtureSetApiKeyActions(t *testing.T, apiKeyID string, actionIDs []string) {
	t.Helper()

	body := map[string]any{"actionIds": actionIDs}
	fixtureDo(t, http.MethodPost, fmt.Sprintf("/org/%s/api-key/%s/actions", testOrgID, apiKeyID), body)
}

// fixtureSessionListApiKeys lists the ROOT API keys via the session API
// GET /api-keys (server/routers/external.ts:1393-1397, handler
// apiKeys/listRootApiKeys.ts), which answers the same {apiKeys:[...]} shape
// as the Integration API org listing but covers root keys.
func fixtureSessionListApiKeys(t *testing.T, client *http.Client) []fixtureApiKey {
	t.Helper()

	var out struct {
		APIKeys []fixtureApiKey `json:"apiKeys"`
	}
	data := fixtureSessionDo(t, client, http.MethodGet, "/api-keys?limit=1000&offset=0", nil)
	if err := json.Unmarshal(data, &out); err != nil {
		t.Fatalf("decoding session API key list: %v", err)
	}
	return out.APIKeys
}

// fixtureSessionListApiKeyActions reads a key's granted action ids via session
// API GET /api-key/:apiKeyId/actions (server/routers/external.ts:1399-1403).
func fixtureSessionListApiKeyActions(t *testing.T, client *http.Client, apiKeyID string) []string {
	t.Helper()

	var out struct {
		Actions []struct {
			ActionID string `json:"actionId"`
		} `json:"actions"`
	}
	data := fixtureSessionDo(t, client, http.MethodGet, fmt.Sprintf("/api-key/%s/actions?limit=1000&offset=0", apiKeyID), nil)
	if err := json.Unmarshal(data, &out); err != nil {
		t.Fatalf("decoding session action list for key %s: %v", apiKeyID, err)
	}

	ids := make([]string, 0, len(out.Actions))
	for _, action := range out.Actions {
		ids = append(ids, action.ActionID)
	}
	return ids
}

// fixtureSessionSetApiKeyActions POSTs the full desired action set via session
// API POST /api-key/:apiKeyId/actions (server/routers/external.ts:1405-1409).
// Like its Integration twin it replaces the key's actions, so callers pass the
// union (setApiKeyActions.ts validates actionIds as a non-empty string array).
func fixtureSessionSetApiKeyActions(t *testing.T, client *http.Client, apiKeyID string, actionIDs []string) {
	t.Helper()

	body := map[string]any{"actionIds": actionIDs}
	fixtureSessionDo(t, client, http.MethodPost, fmt.Sprintf("/api-key/%s/actions", apiKeyID), body)
}

// fixtureFindApiKey locates the fixture Integration API key that testToken
// authenticates with and returns its id, name, and the per-API list and set
// calls for its granted actions, so both roles in this file share one lookup.
// It prefers the Integration API org listing; when the key is a root key —
// which that listing omits, as the gold fixture's testToken is — it falls
// back to the dashboard session API's root-key endpoints after a cookie login
// as testEmail. It fails the test when no listing carries the key.
func fixtureFindApiKey(t *testing.T) (apiKeyID, keyName string, list func(*testing.T) []string, set func(*testing.T, []string)) {
	t.Helper()

	lastChars := testToken
	if len(lastChars) > 4 {
		lastChars = lastChars[len(lastChars)-4:]
	}

	// Preferred path: an org key visible via GET /org/{orgId}/api-keys. A
	// future gold fixture may rotate the fixture key to an org key, in which
	// case no session login is needed at all.
	for _, key := range fixtureListApiKeys(t) {
		if key.LastChars == lastChars {
			id := key.APIKeyID
			return id, key.Name,
				func(t *testing.T) []string { t.Helper(); return fixtureListApiKeyActions(t, id) },
				func(t *testing.T, ids []string) { t.Helper(); fixtureSetApiKeyActions(t, id, ids) }
		}
	}

	// Fallback: testToken is a root key, which the Integration API org list
	// omits, so log into the dashboard and reach the key through the session
	// API's root-key endpoints instead of touching the UI.
	t.Logf("no API key with lastChars %q is listed in org %q via the Integration API; trying the dashboard session API", lastChars, testOrgID)
	session := fixtureSessionLogin(t)
	for _, key := range fixtureSessionListApiKeys(t, session) {
		if key.LastChars == lastChars {
			id := key.APIKeyID
			return id, key.Name,
				func(t *testing.T) []string { t.Helper(); return fixtureSessionListApiKeyActions(t, session, id) },
				func(t *testing.T, ids []string) { t.Helper(); fixtureSessionSetApiKeyActions(t, session, id, ids) }
		}
	}
	t.Fatalf("no API key with lastChars %q was found via the Integration API org listing or the session API root-key listing", lastChars)
	return "", "", nil, nil
}

// fixtureGrantAIActions unions the fixture key's current actions with the AI
// gateway actions, POSTs the union, and proves the grant by creating (and
// deleting) a probe AI provider through the Integration API. list and set
// supply the per-API flavour of the two action calls, so the Integration and
// session paths share this logic. A re-run after the grant took effect is a
// logged no-op.
func fixtureGrantAIActions(t *testing.T, apiKeyID, keyName string, list func(*testing.T) []string, set func(*testing.T, []string)) {
	t.Helper()

	t.Logf("matched fixture API key %q (%s)", keyName, apiKeyID)

	existing := list(t)
	granted := make(map[string]bool, len(existing))
	for _, id := range existing {
		granted[id] = true
	}

	union := append([]string{}, existing...)
	var missing []string
	for _, id := range fixtureAiActionIDs {
		if granted[id] {
			continue
		}
		granted[id] = true
		union = append(union, id)
		missing = append(missing, id)
	}
	if len(missing) == 0 {
		t.Logf("fixture key %s already holds all %d AI actions; nothing to add", apiKeyID, len(fixtureAiActionIDs))
		return
	}

	set(t, union)
	t.Logf("granted %d AI actions to fixture key %s: %s", len(missing), apiKeyID, strings.Join(missing, ", "))

	fixtureProbeGrant(t)
}

// fixtureProbeGrant proves a just-applied AI grant: creating a provider is one
// of the freshly granted actions, so the Integration API must no longer answer
// 403. The probe provider is always deleted again.
func fixtureProbeGrant(t *testing.T) {
	t.Helper()

	var created struct {
		Provider struct {
			ProviderID json.Number `json:"providerId"`
		} `json:"provider"`
	}
	// The server enforces upstreamUrl + capabilities for custom providers
	// even though the OpenAPI create schema marks them optional, and the
	// 1.28.x server DNS-resolves upstreamUrl at create, so the probe needs a
	// resolvable URL: the former https://probe.invalid/v1 answered 400
	// "Could not resolve probe.invalid" after the grant had already
	// succeeded, failing the maintenance run post-grant.
	body := map[string]any{
		"name":        "fixture-grant-probe",
		"type":        "custom",
		"upstreamUrl": "https://example.com/v1",
		"capabilities": []string{
			"openai_chat",
		},
	}
	data := fixtureDo(t, http.MethodPut, fmt.Sprintf("/org/%s/ai-provider", testOrgID), body)
	if err := json.Unmarshal(data, &created); err != nil {
		t.Fatalf("decoding probe provider: %v", err)
	}
	probeID := created.Provider.ProviderID.String()
	if probeID == "" || probeID == "0" {
		t.Fatalf("probe provider created but the response carried no providerId; delete the provider named %q in the UI to clean up", "fixture-grant-probe")
	}
	defer func() {
		fixtureDo(t, http.MethodDelete, fmt.Sprintf("/ai-provider/%s", probeID), nil)
		t.Logf("deleted probe AI provider %s", probeID)
	}()
	t.Logf("grant verified: fixture key created probe AI provider %s via PUT /org/%s/ai-provider", probeID, testOrgID)
}

// TestFixtureKeyHasAiActions asserts the fixture Integration API key holds
// every AI gateway action in fixtureAiActionIDs. It is the always-run
// invariant behind the opt-in grant utility: gated on TF_ACC exactly like the
// rest of the acceptance suite, it turns a bad gold re-seed into an immediate,
// clearly messaged failure here instead of leaving the dependent AI tests to
// fail with 403 "Key does not have permission perform this action" (13 of
// them on 2026-12-10). Like the grant utility it looks the key up through the
// Integration API org listing, falling back to the dashboard session API
// when the key is a root key; it only ever reads the key and never mutates
// the stack.
func TestFixtureKeyHasAiActions(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("Acceptance tests skipped unless env 'TF_ACC' set")
	}

	apiKeyID, _, list, _ := fixtureFindApiKey(t)
	t.Logf("checking fixture API key %s for the %d AI gateway actions", apiKeyID, len(fixtureAiActionIDs))

	granted := make(map[string]bool)
	for _, id := range list(t) {
		granted[id] = true
	}

	var missing []string
	for _, id := range fixtureAiActionIDs {
		if !granted[id] {
			missing = append(missing, id)
		}
	}
	if len(missing) == 0 {
		return
	}

	t.Fatalf("fixture API key %s is missing %d of %d AI gateway actions: %s. The gold fixture was re-seeded without the AI grant; re-apply it against the running test stack with `make test-acc-one TEST=TestFixtureGrantAiActions PANGOLIN_FIXTURE_GRANT=1`, then persist the grant with `make test-save-gold`", apiKeyID, len(missing), len(fixtureAiActionIDs), strings.Join(missing, ", "))
}

// TestFixtureGrantAiActions grants the AI gateway Integration API actions to
// the fixture key and proves the grant took effect. See the file comment for
// the make invocation. It is intentionally not gated on TF_ACC so it can be
// run on its own against the test stack before saving the gold fixture, but
// it skips unless PANGOLIN_FIXTURE_GRANT=1 because the grant is already baked
// into tests/fixtures/db.sqlite.gold.
//
// The key lookup is shared with TestFixtureKeyHasAiActions via
// fixtureFindApiKey: the Integration API org listing first, falling back to
// the dashboard session API's root-key endpoints after a cookie login as
// testEmail.
func TestFixtureGrantAiActions(t *testing.T) {
	if os.Getenv("PANGOLIN_FIXTURE_GRANT") != "1" {
		t.Skip("skipping by default: the AI grant is already baked into tests/fixtures/db.sqlite.gold; run `make test-acc-one TEST=TestFixtureGrantAiActions PANGOLIN_FIXTURE_GRANT=1` to re-apply it against the running test stack")
	}

	apiKeyID, keyName, list, set := fixtureFindApiKey(t)
	fixtureGrantAIActions(t, apiKeyID, keyName, list, set)
}
