package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"testing"

	"github.com/gmpinder/terraform-provider-pangolin/internal/client"
	tfjson "github.com/hashicorp/terraform-json"
	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

const (
	testOrgID    = "test-tf"
	testToken    = "xt346da9r1xy71z.tg4sgocmc7ecebzaw7acasxct34bbt6duzoaizqs"
	testEmail    = "admin@example.com"
	testPassword = "Passw0rd!"
	testURL      = "http://localhost:3003/v1" // Integration API port and prefix
)

var (
	testAccProtoV6ProviderFactories = map[string]func() (tfprotov6.ProviderServer, error){
		"pangolin": providerserver.NewProtocol6WithError(New("test")()),
	}
)

func testAccPreCheck(t *testing.T) {
	t.Helper()

	// Verify API is reachable
	c := client.NewClient(testURL, testToken)
	_, err := c.ListSites(t.Context(), testOrgID)
	if err != nil {
		t.Fatalf("API unreachable or invalid credentials: %v", err)
	}
}

// testRandToken returns the per-test fixture token. The tokens interpolate
// into hostname-shaped values (subdomains, aliases, destination domains), so
// the charset is lowercase alphanumeric only: the usual mixed-case
// alphanumerics would break if any layer of the stack normalized hostnames
// to lowercase.
func testRandToken() string {
	return acctest.RandStringFromCharSet(10, "abcdefghijklmnopqrstuvwxyz0123456789")
}

// testAccCheckGoneAfterDestroy asserts that every object of the given Terraform
// type was actually removed from the API. The harness hands CheckDestroy the
// state captured BEFORE destroy, so this must not assert emptiness; the gone
// callback receives each entry's id and attributes and must return nil only
// when the object is verifiably absent.
func testAccCheckGoneAfterDestroy(typeName string, gone func(id string, attributes map[string]string) error) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		for _, module := range s.Modules {
			for key, objectState := range module.Resources {
				if objectState.Type != typeName || objectState.Primary == nil {
					continue
				}

				if err := gone(objectState.Primary.ID, objectState.Primary.Attributes); err != nil {
					return fmt.Errorf("%q survived destroy: %w", key, err)
				}
			}
		}

		return nil
	}
}

// stateResourceAtAddress finds the resource instance object at address in the
// JSON state handed to ConfigStateChecks implementations. It searches the
// root module only, matching the skill reference and these root-module-only
// fixtures.
//
// One mapping caveat for the migration below: knownvalue.NotNull() replaced
// resource.TestCheckResourceAttrSet and is marginally weaker, since NotNull
// also passes for an empty string ("").
func stateResourceAtAddress(state *tfjson.State, address string) (*tfjson.StateResource, error) {
	if state == nil || state.Values == nil || state.Values.RootModule == nil {
		return nil, fmt.Errorf("no state available")
	}
	for _, r := range state.Values.RootModule.Resources {
		if r.Address == address {
			return r, nil
		}
	}
	return nil, fmt.Errorf("not found in state: %s", address)
}

// stateAttributeValueToString renders one tfjson attribute value with the same
// text the legacy flatmap carried in terraform.State.Primary.Attributes, so
// issueDelete callbacks keep parsing ids exactly as before. The harness decodes
// the JSON state through terraform-exec Show, which defaults to
// UseJSONNumber(true), so numbers arrive as json.Number and stringify as plain
// digits like "22" rather than float-formatted "2.2e+01". The float64 branch
// defends against a decode path without json.Number by formatting with
// strconv.FormatFloat verb 'f', which also avoids scientific notation.
// Composite values (lists, sets, maps) have no flatmap scalar equivalent and
// report ok == false, so callers simply omit them.
func stateAttributeValueToString(value any) (string, bool) {
	switch v := value.(type) {
	case nil:
		return "", false
	case string:
		return v, true
	case bool:
		return strconv.FormatBool(v), true
	case json.Number:
		return v.String(), true
	case float64:
		return strconv.FormatFloat(v, 'f', -1, 64), true
	default:
		return "", false
	}
}

// deleteOutOfBandStateCheck simulates a non-Terraform actor deleting the
// object addressed by resourceName, so the next plan must tolerate a Read that
// finds nothing and destroy must tolerate a DELETE that answers 404. The
// issueDelete callback receives the check's context, the instance's id and its
// attributes, and issues the object specific request.
type deleteOutOfBandStateCheck struct {
	typeName    string
	resource    string
	issueDelete func(ctx context.Context, id string, attributes map[string]string) error
}

func (c deleteOutOfBandStateCheck) CheckState(ctx context.Context, req statecheck.CheckStateRequest, resp *statecheck.CheckStateResponse) {
	r, err := stateResourceAtAddress(req.State, c.resource)
	if err != nil {
		resp.Error = fmt.Errorf("looking up %q in state: %w", c.resource, err)
		return
	}

	if r.Type != c.typeName {
		resp.Error = fmt.Errorf("found %q in state with type %q, expected type %q", c.resource, r.Type, c.typeName)
		return
	}

	attributes := make(map[string]string, len(r.AttributeValues))
	for name, value := range r.AttributeValues {
		if text, ok := stateAttributeValueToString(value); ok {
			attributes[name] = text
		}
	}

	id := attributes["id"]
	if id == "" {
		resp.Error = fmt.Errorf("%q has no non-empty id attribute in the JSON state", c.resource)
		return
	}

	resp.Error = c.issueDelete(ctx, id, attributes)
}

// testAccDeleteOutOfBandStateCheck builds the ConfigStateChecks form of the
// out-of-band delete for a test step.
func testAccDeleteOutOfBandStateCheck(typeName string, resourceName string, issueDelete func(ctx context.Context, id string, attributes map[string]string) error) statecheck.StateCheck {
	return deleteOutOfBandStateCheck{
		typeName:    typeName,
		resource:    resourceName,
		issueDelete: issueDelete,
	}
}

// listContainsCheck is a knownvalue.Check asserting, like the legacy
// resource.TestCheckTypeSetElemAttr / TestCheckTypeSetElemNestedAttrs checks,
// that a list value holds at least one element satisfying each given element
// Check regardless of position. Each expected element gets its own existential
// match, mirroring the legacy ".*" checks, and the matches need not be
// distinct elements because the legacy checks were independent.
type listContainsCheck struct {
	elems []knownvalue.Check
}

func (c listContainsCheck) CheckValue(value any) error {
	otherVal, ok := value.([]any)
	if !ok {
		return fmt.Errorf("expected []any value for list contains check, got: %T", value)
	}

	for _, want := range c.elems {
		matched := false
		for _, elem := range otherVal {
			if err := want.CheckValue(elem); err == nil {
				matched = true
				break
			}
		}

		if !matched {
			return fmt.Errorf("no list element matches expected value: %s; actual list value: %v", want.String(), otherVal)
		}
	}

	return nil
}

// String returns a representation listing each expectation, comma separated.
func (c listContainsCheck) String() string {
	parts := make([]string, 0, len(c.elems))

	for _, want := range c.elems {
		parts = append(parts, want.String())
	}

	return fmt.Sprintf("contains(%s)", strings.Join(parts, ", "))
}

// listContains returns a knownvalue.Check asserting the list holds at least
// one element satisfying each supplied element Check, in any order. Calling
// it with zero expectations is a misuse of the helper; the returned check
// then fails loudly rather than passing vacuously.
func listContains(elems ...knownvalue.Check) knownvalue.Check {
	if len(elems) == 0 {
		return listContainsMisusedCheck{}
	}

	return listContainsCheck{elems: elems}
}

// listContainsMisusedCheck is the sentinel returned when listContains is
// called with zero expectations, so a mis-wired check list fails loudly
// instead of silently passing every list value.
type listContainsMisusedCheck struct{}

func (listContainsMisusedCheck) CheckValue(value any) error {
	return fmt.Errorf("listContains was misused with zero element expectations; refusing a vacuous pass, actual value: %v", value)
}

// String represents the misused state.
func (listContainsMisusedCheck) String() string {
	return "misused listContains with zero element expectations"
}
