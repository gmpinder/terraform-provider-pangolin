// AI gateway attribute contract tests for pangolin_resource. The ai_providers
// and ai_models list attributes replace the removed attachment resource: the
// server's set endpoints are whole-list replaces, which map 1:1 onto an
// attribute. The signed-off examples
// (examples/resources/pangolin_resource/resource_inference_providers.tf and
// resource_inference_models.tf) are the shape these tests pin:
//
//   - ai_providers entries are {provider_id, access_mode, enabled}. Omitted
//     access_mode and enabled land in state as the server-normalized defaults
//     ("inherit" and true); explicit values echo verbatim. The provider's
//     response-only echoes (nice_id, name, type, provider_enabled) are NOT
//     part of the attribute — the per-element ObjectExact-shape assertions
//     fail if they leak into state. The attributes carry set semantics: the
//     server's list endpoints have no ORDER BY (the observed order is
//     ascending catalog-entity id, a join-scan artifact unrelated to the
//     config order), so state may hold the entries in any order and the
//     assertions are order-independent.
//   - ai_models entries are {model_id, list_type}; list_type is always set in
//     config and pinned by the model's provider-catalog entry. Selecting
//     models requires at least one select-mode attachment, and the
//     implementation must order the attachment write ahead of the model write
//     within one resource so a single config needs no depends_on.
//   - Removing an attribute from config clears it server-side (the set
//     endpoint's empty array) and converges state to null — the headers
//     precedent, TestAccResource_UpdateClearsRemovedHeaders.
//
// The site-resource half of the same contract lives in
// resource_site_resource_test.go (TestAccSiteResource_Inference and
// TestAccSiteResource_InferenceAiProviders) and reuses the out-of-band
// machinery in this file.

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

// TestAccResource_InferenceAiProviders pins the ai_providers attribute on an
// inference-mode pangolin_resource: the example's three entry shapes in one
// set (defaults, explicit select mode, disabled attachment), an in-place
// update that drops an entry without replacing the resource, and removal
// from config clearing the server list and converging state to null. Set
// semantics keep the assertions order-independent: membership is pinned by
// testAccCheckAiProvidersSet, which resolves each sibling provider id from
// the refreshed state instead of pinning slice indices the server's list
// order can never track.
func TestAccResource_InferenceAiProviders(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("Acceptance tests skipped unless env 'TF_ACC' set")
	}

	// The fixture identities embed a random token so parallel runs never
	// share them. The API keys are content, not identities, but carry the
	// token anyway so every run is fresh.
	rName := testRandToken()
	name := fmt.Sprintf("test-ai-providers-resource-%s", rName)
	subdomain := fmt.Sprintf("test-ai-providers-%s", rName)
	inheritProvider := fmt.Sprintf("Test Inherit AI Provider %s", rName)
	selectProvider := fmt.Sprintf("Test Select AI Provider %s", rName)
	disabledProvider := fmt.Sprintf("Test Disabled AI Provider %s", rName)
	apiKey := fmt.Sprintf("sk-ai-providers-%s", rName)

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckGoneAfterDestroy("pangolin_resource", testAccCheckResourceGone),
		Steps: []resource.TestStep{
			{
				// Create and Read testing: one set-endpoint write
				// carries the whole list, so the entries need no
				// depends_on serialization between them. State must
				// hold each entry with exactly the three config
				// fields; the omitted access_mode and enabled on the
				// inherit and disabled entries land as the
				// server-normalized defaults (inherit, true). Under
				// set semantics the entry order is irrelevant: the
				// server's list order is unrelated to the config
				// order, so the membership check resolves each
				// sibling provider id from state instead of pinning
				// slice indices.
				Config: testAccResourceConfigInferenceAiProviders(name, subdomain, inheritProvider, selectProvider, disabledProvider, apiKey),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("mode"), knownvalue.StringExact("inference")),
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("ai_providers"), knownvalue.SetSizeExact(3)),
					testAccCheckAiProvidersSet("pangolin_resource.test",
						// The inherit entry: the server normalizes
						// the omitted access_mode to inherit.
						aiProviderEntry("pangolin_ai_provider.inherit", "inherit", true),
						// The select entry: explicit select mode.
						aiProviderEntry("pangolin_ai_provider.select", "select", true),
						// The disabled entry: explicit enabled =
						// false with the normalized access_mode.
						aiProviderEntry("pangolin_ai_provider.disabled", "inherit", false),
					),
				},
			},
			{
				// Update and Read testing: drop the disabled entry and
				// make the select entry fully explicit. Under set
				// semantics the entry order in the body is
				// irrelevant; the membership change alone is what the
				// step pins. The attribute must update in place — the
				// PreApply plan check fails the step on any other
				// resource action, most importantly a replacement.
				Config: testAccResourceConfigInferenceAiProvidersUpdated(name, subdomain, inheritProvider, selectProvider, disabledProvider, apiKey),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("pangolin_resource.test", plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("ai_providers"), knownvalue.SetSizeExact(2)),
					// The select entry, now explicit in both fields.
					// The inherit entry, defaults normalized.
					testAccCheckAiProvidersSet("pangolin_resource.test",
						aiProviderEntry("pangolin_ai_provider.select", "select", true),
						aiProviderEntry("pangolin_ai_provider.inherit", "inherit", true),
					),
				},
			},
			{
				// Removing the attribute from config must clear it
				// server-side (the set endpoint's empty array) and
				// converge state to null, per the headers precedent.
				// The required empty refresh plan proves Read did not
				// resurrect the old list; the API-level check proves
				// the server holds no attachments — the state pin alone
				// cannot see server-side residue.
				Config: testAccResourceConfigInferenceAiProvidersRemoved(name, subdomain, inheritProvider, selectProvider, disabledProvider, apiKey),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("ai_providers"), knownvalue.Null()),
					testAccResourceAPIStateCheck("pangolin_resource", "pangolin_resource.test", testAccCheckResourceAiProvidersCleared),
				},
			},
		},
	})
}

// TestAccResource_InferenceAiModels pins the ai_models attribute: the full
// chain of a select-mode attachment, two catalog models, and the selection,
// then an in-place selection update, then the two server-enforced error
// boundaries — model lists require at least one select-mode attachment even
// for an empty list, and list_type is pinned by the provider-catalog entry.
func TestAccResource_InferenceAiModels(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("Acceptance tests skipped unless env 'TF_ACC' set")
	}

	// The fixture identities embed a random token so parallel runs never
	// share them. The catalog model keys are content, not identities, and
	// stay fixed: uniqueness is scoped to the per-run provider.
	rName := testRandToken()
	name := fmt.Sprintf("test-ai-models-resource-%s", rName)
	subdomain := fmt.Sprintf("test-ai-models-%s", rName)
	providerName := fmt.Sprintf("Test Models AI Provider %s", rName)
	apiKey := fmt.Sprintf("sk-ai-models-%s", rName)

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckGoneAfterDestroy("pangolin_resource", testAccCheckResourceGone),
		Steps: []resource.TestStep{
			{
				// Create and Read testing: both attributes live on the
				// same resource, so the implementation must order the
				// attachment write ahead of the model write — no
				// depends_on is needed, and a single apply must land
				// the whole chain.
				Config: testAccResourceConfigInferenceAiModels(name, subdomain, providerName, apiKey),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("mode"), knownvalue.StringExact("inference")),
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("ai_providers"), knownvalue.SetSizeExact(1)),
					testAccCheckAiProvidersSet("pangolin_resource.test",
						aiProviderEntry("pangolin_ai_provider.models", "select", true),
					),
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("ai_models"), knownvalue.SetSizeExact(2)),
					testAccCheckAiModelsSet("pangolin_resource.test",
						aiModelEntry("pangolin_ai_model.allowed", "allow"),
						aiModelEntry("pangolin_ai_model.denied", "block"),
					),
				},
			},
			{
				// Update and Read testing: drop the allow entry from
				// the selection in place. The attachment is untouched,
				// so it must still read back as select.
				Config: testAccResourceConfigInferenceAiModelsUpdated(name, subdomain, providerName, apiKey),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("pangolin_resource.test", plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("ai_models"), knownvalue.SetSizeExact(1)),
					testAccCheckAiModelsSet("pangolin_resource.test",
						aiModelEntry("pangolin_ai_model.denied", "block"),
					),
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("ai_providers"), knownvalue.SetSizeExact(1)),
					testAccCheckAiProvidersSet("pangolin_resource.test",
						aiProviderEntry("pangolin_ai_provider.models", "select", true),
					),
				},
			},
			{
				// Eligibility error: the attachment flips to inherit
				// mode while the selection is cleared. The server
				// enforces eligibility even for an empty list, and the
				// attachment write runs first, so the model write must
				// fail with the select-mode requirement. The regexp is
				// wrap-tolerant (\s+ between words) because the
				// provider may wrap the server message.
				Config:      testAccResourceConfigInferenceAiModelsInheritAttachment(name, subdomain, providerName, apiKey),
				ExpectError: regexp.MustCompile(`(?i)Set\s+at\s+least\s+one\s+attached\s+AI\s+provider\s+to\s+select\s+mode\s+before\s+managing\s+model\s+lists`),
			},
			{
				// Catalog-mismatch error: the attachment returns to
				// select mode (the pre-apply refresh sees the failed
				// step's server state, so the attachment fix lands
				// before the model write) and the selection asks for
				// list_type "block" on a model whose catalog entry is
				// "allow". The server pins list_type to the catalog
				// entry, so the write can never store it.
				Config:      testAccResourceConfigInferenceAiModelsListTypeMismatch(name, subdomain, providerName, apiKey),
				ExpectError: regexp.MustCompile(`(?i)Model\s+\d+\s+must\s+use\s+listType`),
			},
		},
	})
}

// TestAccResource_InferenceAiAttributesDrift pins that Read reflects
// out-of-band changes to both attributes and that recovery updates in place:
// detaching an attachment, removing a model entry, and the prune path where
// flipping the attachment out of select mode empties the server's model rows
// — normal drift the Read must reflect, not error on. Every drift step's
// ExpectNonEmptyPlan is assertive (the harness fails an empty refresh plan),
// so a Read that ignored the drift fails the step.
func TestAccResource_InferenceAiAttributesDrift(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("Acceptance tests skipped unless env 'TF_ACC' set")
	}

	// The fixture identities embed a random token so parallel runs never
	// share them.
	rName := testRandToken()
	name := fmt.Sprintf("test-ai-drift-resource-%s", rName)
	subdomain := fmt.Sprintf("test-ai-drift-%s", rName)
	selectProvider := fmt.Sprintf("Test Drift Select AI Provider %s", rName)
	inheritProvider := fmt.Sprintf("Test Drift Inherit AI Provider %s", rName)
	apiKey := fmt.Sprintf("sk-ai-drift-%s", rName)

	driftConfig := testAccResourceConfigInferenceAiDrift(name, subdomain, selectProvider, inheritProvider, apiKey)
	bothAttachments := []statecheck.StateCheck{
		statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("ai_providers"), knownvalue.SetSizeExact(2)),
		testAccCheckAiProvidersSet("pangolin_resource.test",
			aiProviderEntry("pangolin_ai_provider.select", "select", true),
			aiProviderEntry("pangolin_ai_provider.inherit", "inherit", true),
		),
	}
	bothModels := []statecheck.StateCheck{
		statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("ai_models"), knownvalue.SetSizeExact(2)),
		testAccCheckAiModelsSet("pangolin_resource.test",
			aiModelEntry("pangolin_ai_model.allowed", "allow"),
			aiModelEntry("pangolin_ai_model.denied", "block"),
		),
	}

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckGoneAfterDestroy("pangolin_resource", testAccCheckResourceGone),
		Steps: []resource.TestStep{
			{
				// Baseline: a select attachment, an inherit
				// attachment, and a two-model selection.
				Config: driftConfig,
				ConfigStateChecks: append(append([]statecheck.StateCheck{
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("mode"), knownvalue.StringExact("inference")),
				}, bothAttachments...), bothModels...),
			},
			{
				// Attachment detach drift: a non-Terraform actor
				// re-sets the attachment list without the inherit
				// provider. The refresh must show the attribute
				// shrunk, so the refresh plan must be non-empty.
				Config: driftConfig,
				ConfigStateChecks: []statecheck.StateCheck{
					testAccAIOutOfBandStateCheck("pangolin_resource", "pangolin_resource.test", func(ctx context.Context, c *client.Client, resourceID int64, state *tfjson.State) error {
						return testAccDetachAiProviderOutOfBand(ctx, c, resourceID, state, "pangolin_ai_provider.inherit")
					}),
				},
				ExpectNonEmptyPlan: true,
			},
			{
				// Recovery: the same config must update in place and
				// restore the full attachment list; the model
				// selection is untouched.
				Config: driftConfig,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("pangolin_resource.test", plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: append(append([]statecheck.StateCheck{}, bothAttachments...), bothModels...),
			},
			{
				// Model removal drift: a non-Terraform actor re-sets
				// the selection without the allow entry.
				Config: driftConfig,
				ConfigStateChecks: []statecheck.StateCheck{
					testAccAIOutOfBandStateCheck("pangolin_resource", "pangolin_resource.test", func(ctx context.Context, c *client.Client, resourceID int64, state *tfjson.State) error {
						return testAccRemoveAiModelOutOfBand(ctx, c, resourceID, state, "pangolin_ai_model.allowed")
					}),
				},
				ExpectNonEmptyPlan: true,
			},
			{
				// Recovery: the selection must come back whole.
				Config: driftConfig,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("pangolin_resource.test", plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: append(append([]statecheck.StateCheck{}, bothAttachments...), bothModels...),
			},
			{
				// Prune drift: flip the select attachment to inherit
				// out-of-band. The server prunes the resource's model
				// rows when its attachments lose select mode, so the
				// follow-up API check asserts the server-side prune;
				// the refresh plan must be non-empty because Read
				// reflects both the mode flip and the emptied
				// selection.
				Config: driftConfig,
				ConfigStateChecks: append([]statecheck.StateCheck{
					testAccAIOutOfBandStateCheck("pangolin_resource", "pangolin_resource.test", func(ctx context.Context, c *client.Client, resourceID int64, state *tfjson.State) error {
						return testAccFlipAiProviderAccessModeOutOfBand(ctx, c, resourceID, state, "pangolin_ai_provider.select", "inherit")
					}),
				},
					testAccResourceAPIStateCheck("pangolin_resource", "pangolin_resource.test", testAccCheckResourceAiModelsPruned),
				),
				ExpectNonEmptyPlan: true,
			},
			{
				// Recovery: the attachment must return to select mode
				// and the selection come back. This step also pins the
				// write order: the attachment write runs before the
				// model write, or the model write would fail the
				// select-mode eligibility gate.
				Config: driftConfig,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("pangolin_resource.test", plancheck.ResourceActionUpdate),
					},
				},
				ConfigStateChecks: append(append([]statecheck.StateCheck{}, bothAttachments...), bothModels...),
			},
		},
	})
}

// aiSetExpectation is one expected member of a set attribute: the sibling
// fixture whose "id" the entry must carry, the member name carrying that id,
// and the entry's remaining members with their expected rendered values
// (booleans render as "true"/"false", the way stateAttributeValueToString
// stringifies them).
type aiSetExpectation struct {
	idAddr   string
	idMember string
	members  map[string]string
}

// aiProviderEntry expects an ai_providers entry attached to the provider at
// providerAddr with the given access mode and enabled flag.
func aiProviderEntry(providerAddr, accessMode string, enabled bool) aiSetExpectation {
	return aiSetExpectation{
		idAddr:   providerAddr,
		idMember: "provider_id",
		members:  map[string]string{"access_mode": accessMode, "enabled": strconv.FormatBool(enabled)},
	}
}

// aiModelEntry expects an ai_models entry selecting the catalog model at
// modelAddr with the given list type.
func aiModelEntry(modelAddr, listType string) aiSetExpectation {
	return aiSetExpectation{
		idAddr:   modelAddr,
		idMember: "model_id",
		members:  map[string]string{"list_type": listType},
	}
}

// aiSetMembershipCheck asserts that a set attribute of a state resource holds
// an element for each expectation, in any order. The server's list endpoints
// have no ORDER BY — the observed order is ascending catalog-entity id, an
// artifact unrelated to the config order — so index-based assertions fail
// spuriously, and knownvalue sets cannot reach CompareValuePairs-style
// cross-resource comparisons (an id is only known after apply). This check
// resolves each sibling fixture's id from the refreshed JSON state by
// address — the same plumbing the out-of-band mutators use via
// stateResourceIntAttribute — and matches elements SetPartial-style: each
// element is consumed by at most one expectation, so distinct expectations
// never share an element. Pair it with knownvalue.SetSizeExact to pin the
// whole membership.
type aiSetMembershipCheck struct {
	resource     string
	attribute    string
	expectations []aiSetExpectation
}

func (c aiSetMembershipCheck) CheckState(ctx context.Context, req statecheck.CheckStateRequest, resp *statecheck.CheckStateResponse) {
	r, err := stateResourceAtAddress(req.State, c.resource)
	if err != nil {
		resp.Error = fmt.Errorf("looking up %q in state: %w", c.resource, err)
		return
	}

	value, ok := r.AttributeValues[c.attribute].([]any)
	if !ok {
		resp.Error = fmt.Errorf("%q attribute %q is not a set in the JSON state (got %T)", c.resource, c.attribute, r.AttributeValues[c.attribute])
		return
	}

	used := make([]bool, len(value))
	for _, want := range c.expectations {
		id, err := stateResourceIntAttribute(req.State, want.idAddr, "id")
		if err != nil {
			resp.Error = err
			return
		}

		matched := false
		for i, elem := range value {
			if used[i] {
				continue
			}

			entry, ok := elem.(map[string]any)
			if !ok {
				resp.Error = fmt.Errorf("%q set attribute %q element %d is not an object (got %T)", c.resource, c.attribute, i, elem)
				return
			}

			idText, ok := stateAttributeValueToString(entry[want.idMember])
			if !ok || idText != strconv.Itoa(id) {
				continue
			}

			membersMatch := true
			for name, expected := range want.members {
				got, ok := stateAttributeValueToString(entry[name])
				if !ok || got != expected {
					membersMatch = false
					break
				}
			}

			if membersMatch {
				used[i] = true
				matched = true
				break
			}
		}

		if !matched {
			resp.Error = fmt.Errorf("%q set attribute %q holds no element with %s %d and members %v; actual set: %v", c.resource, c.attribute, want.idMember, id, want.members, value)
			return
		}
	}
}

// testAccCheckAiProvidersSet builds the ConfigStateChecks form of the
// ai_providers membership assertion. The sibling provider addresses resolve
// from the same refreshed state, so the check pins which attachment carries
// which access mode and enabled flag without pinning slice order.
func testAccCheckAiProvidersSet(resource string, expectations ...aiSetExpectation) statecheck.StateCheck {
	return aiSetMembershipCheck{resource: resource, attribute: "ai_providers", expectations: expectations}
}

// testAccCheckAiModelsSet builds the ConfigStateChecks form of the ai_models
// membership assertion.
func testAccCheckAiModelsSet(resource string, expectations ...aiSetExpectation) statecheck.StateCheck {
	return aiSetMembershipCheck{resource: resource, attribute: "ai_models", expectations: expectations}
}

// aiAttributesOutOfBandCheck performs a non-Terraform write against the AI
// gateway attributes of the resource instance held in state, so the step's
// post-apply refresh sees server-side drift the attribute must reflect. Like
// deleteOutOfBandStateCheck, it asserts the instance's Terraform type so an
// address copied from another construct fails loudly instead of mutating the
// wrong object, and the mutate callback rides the check's own context. The
// mutate callback receives the check's client, the instance's numeric id, and
// the full JSON state, so it can resolve sibling fixture ids by address.
type aiAttributesOutOfBandCheck struct {
	typeName string
	resource string
	mutate   func(ctx context.Context, c *client.Client, resourceID int64, state *tfjson.State) error
}

func (c aiAttributesOutOfBandCheck) CheckState(ctx context.Context, req statecheck.CheckStateRequest, resp *statecheck.CheckStateResponse) {
	r, err := stateResourceAtAddress(req.State, c.resource)
	if err != nil {
		resp.Error = fmt.Errorf("looking up %q in state: %w", c.resource, err)
		return
	}

	if r.Type != c.typeName {
		resp.Error = fmt.Errorf("found %q in state with type %q, expected type %q", c.resource, r.Type, c.typeName)
		return
	}

	idText, ok := stateAttributeValueToString(r.AttributeValues["id"])
	if !ok || idText == "" {
		resp.Error = fmt.Errorf("%q has no non-empty id attribute in the JSON state", c.resource)
		return
	}

	id, err := strconv.ParseInt(idText, 10, 64)
	if err != nil {
		resp.Error = fmt.Errorf("resource id %q is not an integer: %w", idText, err)
		return
	}

	resp.Error = c.mutate(ctx, client.NewClient(testURL, testToken), id, req.State)
}

// testAccAIOutOfBandStateCheck builds the ConfigStateChecks form of an
// out-of-band AI gateway attribute write, mirroring
// testAccDeleteOutOfBandStateCheck. Append it after the attribute assertions
// it follows, the way the house appends its out-of-band deletes.
func testAccAIOutOfBandStateCheck(typeName string, resourceName string, mutate func(ctx context.Context, c *client.Client, resourceID int64, state *tfjson.State) error) statecheck.StateCheck {
	return aiAttributesOutOfBandCheck{typeName: typeName, resource: resourceName, mutate: mutate}
}

// testAccDetachAiProviderOutOfBand re-sets the resource's attachment list
// without the provider held at providerAddr, keeping every surviving entry's
// access mode and enabled flag explicit so the detach does not also normalize
// them server-side.
func testAccDetachAiProviderOutOfBand(ctx context.Context, c *client.Client, resourceID int64, state *tfjson.State, providerAddr string) error {
	providerID, err := stateResourceIntAttribute(state, providerAddr, "id")
	if err != nil {
		return err
	}

	providers, err := c.ListResourceAiProviders(ctx, resourceID)
	if err != nil {
		return fmt.Errorf("GET /resource/%d/ai-providers: %w", resourceID, err)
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

	if err := c.SetResourceAiProviders(ctx, resourceID, kept); err != nil {
		return fmt.Errorf("POST /resource/%d/ai-providers detaching provider %d out-of-band: %w", resourceID, providerID, err)
	}

	return nil
}

// testAccRemoveAiModelOutOfBand re-sets the resource's model selection
// without the catalog model held at modelAddr, keeping the surviving
// entries' list types verbatim.
func testAccRemoveAiModelOutOfBand(ctx context.Context, c *client.Client, resourceID int64, state *tfjson.State, modelAddr string) error {
	modelID, err := stateResourceIntAttribute(state, modelAddr, "id")
	if err != nil {
		return err
	}

	models, err := c.ListResourceAiModels(ctx, resourceID)
	if err != nil {
		return fmt.Errorf("GET /resource/%d/ai-models: %w", resourceID, err)
	}

	kept := make([]client.ResourceAiModelEntry, 0, len(models))
	for _, model := range models {
		if model.ModelID == modelID {
			continue
		}
		kept = append(kept, client.ResourceAiModelEntry{
			ModelID:  model.ModelID,
			ListType: model.ListType,
		})
	}

	if err := c.SetResourceAiModels(ctx, resourceID, kept); err != nil {
		return fmt.Errorf("POST /resource/%d/ai-models removing model %d out-of-band: %w", resourceID, modelID, err)
	}

	return nil
}

// testAccFlipAiProviderAccessModeOutOfBand re-sets the attachment list with
// the attachment at providerAddr moved to the given access mode, keeping
// every other entry verbatim. Flipping a select-mode attachment to inherit
// makes the server prune the resource's model rows.
func testAccFlipAiProviderAccessModeOutOfBand(ctx context.Context, c *client.Client, resourceID int64, state *tfjson.State, providerAddr, accessMode string) error {
	providerID, err := stateResourceIntAttribute(state, providerAddr, "id")
	if err != nil {
		return err
	}

	providers, err := c.ListResourceAiProviders(ctx, resourceID)
	if err != nil {
		return fmt.Errorf("GET /resource/%d/ai-providers: %w", resourceID, err)
	}

	entries := make([]client.ResourceAiProviderAttachment, 0, len(providers))
	for _, provider := range providers {
		entry := client.ResourceAiProviderAttachment{
			ProviderID: provider.ProviderID,
			AccessMode: stringPtr(provider.AccessMode),
			Enabled:    boolPtr(provider.Enabled),
		}
		if provider.ProviderID == providerID {
			entry.AccessMode = stringPtr(accessMode)
		}
		entries = append(entries, entry)
	}

	if err := c.SetResourceAiProviders(ctx, resourceID, entries); err != nil {
		return fmt.Errorf("POST /resource/%d/ai-providers flipping provider %d to %q out-of-band: %w", resourceID, providerID, accessMode, err)
	}

	return nil
}

// testAccCheckResourceAiModelsPruned asserts the server holds no model rows
// for the resource. The server prunes a resource's model rows when its
// attachments lose select mode (prunePublicResourceModelsToSelectProviders),
// so an out-of-band flip from select to inherit must leave the selection
// empty server-side; Read then reflects the emptying without erroring.
func testAccCheckResourceAiModelsPruned(ctx context.Context, c *client.Client, id int64) error {
	models, err := c.ListResourceAiModels(ctx, id)
	if err != nil {
		return fmt.Errorf("GET /resource/%d/ai-models: %w", id, err)
	}

	if len(models) > 0 {
		return fmt.Errorf("GET /resource/%d/ai-models still holds %d model rows after the attachment lost select mode out-of-band: %v", id, len(models), models)
	}

	return nil
}

// testAccCheckResourceAiProvidersCleared asserts the server holds no
// attachments for the resource after the config removed the attribute: the
// removal must ride the set endpoint's empty array, not merely drop the
// attribute from state.
func testAccCheckResourceAiProvidersCleared(ctx context.Context, c *client.Client, id int64) error {
	providers, err := c.ListResourceAiProviders(ctx, id)
	if err != nil {
		return fmt.Errorf("GET /resource/%d/ai-providers: %w", id, err)
	}

	if len(providers) > 0 {
		return fmt.Errorf("GET /resource/%d/ai-providers still holds %d attachments after the config removed the attribute: %v", id, len(providers), providers)
	}

	return nil
}

// stateResourceIntAttribute reads a numeric attribute of the resource at
// address from the JSON state and returns it as int — the wire type the
// client carries provider and model ids in. It serves the sibling lookups
// the out-of-band AI gateway mutators need, mirroring the id plumbing of
// deleteOutOfBandStateCheck.
func stateResourceIntAttribute(state *tfjson.State, address string, attributeName string) (int, error) {
	r, err := stateResourceAtAddress(state, address)
	if err != nil {
		return 0, fmt.Errorf("looking up %q in state: %w", address, err)
	}

	text, ok := stateAttributeValueToString(r.AttributeValues[attributeName])
	if !ok || text == "" {
		return 0, fmt.Errorf("%q has no non-empty %s attribute in the JSON state", address, attributeName)
	}

	parsed, err := strconv.Atoi(text)
	if err != nil {
		return 0, fmt.Errorf("%s attribute %q of %q is not an integer: %w", attributeName, text, address, err)
	}

	return parsed, nil
}

// stringPtr and boolPtr build the set-body pointers of
// client.ResourceAiProviderAttachment: a set pointer sends the explicit
// value, while a nil lets the server default apply. The out-of-band mutators
// set both so their rewrites never normalize surviving entries.
func stringPtr(s string) *string { return &s }
func boolPtr(b bool) *bool       { return &b }

func testAccResourceConfigInferenceAiProviders(name, subdomain, inheritProvider, selectProvider, disabledProvider, apiKey string) string {
	return fmt.Sprintf(`
provider "pangolin" {
	base_url = %[1]q
	token    = %[2]q
}

resource "pangolin_ai_provider" "inherit" {
	org_id       = %[3]q
	name         = %[4]q
	type         = "openai"
	api_key      = %[7]q
	upstream_url = "https://api.openai.com/v1"
	enabled      = true
}

resource "pangolin_ai_provider" "select" {
	org_id       = %[3]q
	name         = %[5]q
	type         = "openai"
	api_key      = %[7]q
	upstream_url = "https://api.openai.com/v1"
	enabled      = true
}

resource "pangolin_ai_provider" "disabled" {
	org_id       = %[3]q
	name         = %[6]q
	type         = "openai"
	api_key      = %[7]q
	upstream_url = "https://api.openai.com/v1"
	enabled      = true
}

resource "pangolin_resource" "test" {
	org_id    = %[3]q
	name      = %[8]q
	mode      = "inference"
	subdomain = %[9]q
	domain_id = "local"
	enabled   = true

	ai_providers = [
		{
			provider_id = pangolin_ai_provider.inherit.id
		},
		{
			provider_id = pangolin_ai_provider.select.id
			access_mode = "select"
		},
		{
			provider_id = pangolin_ai_provider.disabled.id
			enabled     = false
		},
	]
}
`, testURL, testToken, testOrgID, inheritProvider, selectProvider, disabledProvider, apiKey, name, subdomain)
}

// testAccResourceConfigInferenceAiProvidersUpdated drops the disabled entry
// and makes the select entry fully explicit. Under set semantics the entry
// order in the body is irrelevant; the membership change is what the step
// pins. The three provider fixtures stay byte-identical so they survive the
// step without a diff.
func testAccResourceConfigInferenceAiProvidersUpdated(name, subdomain, inheritProvider, selectProvider, disabledProvider, apiKey string) string {
	return fmt.Sprintf(`
provider "pangolin" {
	base_url = %[1]q
	token    = %[2]q
}

resource "pangolin_ai_provider" "inherit" {
	org_id       = %[3]q
	name         = %[4]q
	type         = "openai"
	api_key      = %[7]q
	upstream_url = "https://api.openai.com/v1"
	enabled      = true
}

resource "pangolin_ai_provider" "select" {
	org_id       = %[3]q
	name         = %[5]q
	type         = "openai"
	api_key      = %[7]q
	upstream_url = "https://api.openai.com/v1"
	enabled      = true
}

resource "pangolin_ai_provider" "disabled" {
	org_id       = %[3]q
	name         = %[6]q
	type         = "openai"
	api_key      = %[7]q
	upstream_url = "https://api.openai.com/v1"
	enabled      = true
}

resource "pangolin_resource" "test" {
	org_id    = %[3]q
	name      = %[8]q
	mode      = "inference"
	subdomain = %[9]q
	domain_id = "local"
	enabled   = true

	ai_providers = [
		{
			provider_id = pangolin_ai_provider.select.id
			access_mode = "select"
			enabled     = true
		},
		{
			provider_id = pangolin_ai_provider.inherit.id
		},
	]
}
`, testURL, testToken, testOrgID, inheritProvider, selectProvider, disabledProvider, apiKey, name, subdomain)
}

// testAccResourceConfigInferenceAiProvidersRemoved keeps the three provider
// fixtures and drops the attribute entirely: the removal must clear the
// server list and converge state to null.
func testAccResourceConfigInferenceAiProvidersRemoved(name, subdomain, inheritProvider, selectProvider, disabledProvider, apiKey string) string {
	return fmt.Sprintf(`
provider "pangolin" {
	base_url = %[1]q
	token    = %[2]q
}

resource "pangolin_ai_provider" "inherit" {
	org_id       = %[3]q
	name         = %[4]q
	type         = "openai"
	api_key      = %[7]q
	upstream_url = "https://api.openai.com/v1"
	enabled      = true
}

resource "pangolin_ai_provider" "select" {
	org_id       = %[3]q
	name         = %[5]q
	type         = "openai"
	api_key      = %[7]q
	upstream_url = "https://api.openai.com/v1"
	enabled      = true
}

resource "pangolin_ai_provider" "disabled" {
	org_id       = %[3]q
	name         = %[6]q
	type         = "openai"
	api_key      = %[7]q
	upstream_url = "https://api.openai.com/v1"
	enabled      = true
}

resource "pangolin_resource" "test" {
	org_id    = %[3]q
	name      = %[8]q
	mode      = "inference"
	subdomain = %[9]q
	domain_id = "local"
	enabled   = true
}
`, testURL, testToken, testOrgID, inheritProvider, selectProvider, disabledProvider, apiKey, name, subdomain)
}

func testAccResourceConfigInferenceAiModels(name, subdomain, providerName, apiKey string) string {
	return fmt.Sprintf(`
provider "pangolin" {
	base_url = %[1]q
	token    = %[2]q
}

resource "pangolin_ai_provider" "models" {
	org_id       = %[3]q
	name         = %[4]q
	type         = "openai"
	api_key      = %[5]q
	upstream_url = "https://api.openai.com/v1"
	enabled      = true
}

resource "pangolin_ai_model" "allowed" {
	provider_id = pangolin_ai_provider.models.id
	model_key   = "gpt-4o"
	name        = "GPT-4o"
	list_type   = "allow"
}

resource "pangolin_ai_model" "denied" {
	provider_id = pangolin_ai_provider.models.id
	model_key   = "o1"
	name        = "o1"
	list_type   = "block"
}

resource "pangolin_resource" "test" {
	org_id    = %[3]q
	name      = %[6]q
	mode      = "inference"
	subdomain = %[7]q
	domain_id = "local"
	enabled   = true

	ai_providers = [
		{
			provider_id = pangolin_ai_provider.models.id
			access_mode = "select"
		},
	]

	ai_models = [
		{
			model_id  = pangolin_ai_model.allowed.id
			list_type = "allow"
		},
		{
			model_id  = pangolin_ai_model.denied.id
			list_type = "block"
		},
	]
}
`, testURL, testToken, testOrgID, providerName, apiKey, name, subdomain)
}

// testAccResourceConfigInferenceAiModelsUpdated drops the allow entry from
// the selection; the attachment stays select so the eligibility gate still
// passes.
func testAccResourceConfigInferenceAiModelsUpdated(name, subdomain, providerName, apiKey string) string {
	return fmt.Sprintf(`
provider "pangolin" {
	base_url = %[1]q
	token    = %[2]q
}

resource "pangolin_ai_provider" "models" {
	org_id       = %[3]q
	name         = %[4]q
	type         = "openai"
	api_key      = %[5]q
	upstream_url = "https://api.openai.com/v1"
	enabled      = true
}

resource "pangolin_ai_model" "allowed" {
	provider_id = pangolin_ai_provider.models.id
	model_key   = "gpt-4o"
	name        = "GPT-4o"
	list_type   = "allow"
}

resource "pangolin_ai_model" "denied" {
	provider_id = pangolin_ai_provider.models.id
	model_key   = "o1"
	name        = "o1"
	list_type   = "block"
}

resource "pangolin_resource" "test" {
	org_id    = %[3]q
	name      = %[6]q
	mode      = "inference"
	subdomain = %[7]q
	domain_id = "local"
	enabled   = true

	ai_providers = [
		{
			provider_id = pangolin_ai_provider.models.id
			access_mode = "select"
		},
	]

	ai_models = [
		{
			model_id  = pangolin_ai_model.denied.id
			list_type = "block"
		},
	]
}
`, testURL, testToken, testOrgID, providerName, apiKey, name, subdomain)
}

// testAccResourceConfigInferenceAiModelsInheritAttachment flips the
// attachment to inherit mode (no access_mode) and clears the selection: the
// model write must fail the select-mode eligibility gate even though the
// planned list is empty.
func testAccResourceConfigInferenceAiModelsInheritAttachment(name, subdomain, providerName, apiKey string) string {
	return fmt.Sprintf(`
provider "pangolin" {
	base_url = %[1]q
	token    = %[2]q
}

resource "pangolin_ai_provider" "models" {
	org_id       = %[3]q
	name         = %[4]q
	type         = "openai"
	api_key      = %[5]q
	upstream_url = "https://api.openai.com/v1"
	enabled      = true
}

resource "pangolin_ai_model" "allowed" {
	provider_id = pangolin_ai_provider.models.id
	model_key   = "gpt-4o"
	name        = "GPT-4o"
	list_type   = "allow"
}

resource "pangolin_ai_model" "denied" {
	provider_id = pangolin_ai_provider.models.id
	model_key   = "o1"
	name        = "o1"
	list_type   = "block"
}

resource "pangolin_resource" "test" {
	org_id    = %[3]q
	name      = %[6]q
	mode      = "inference"
	subdomain = %[7]q
	domain_id = "local"
	enabled   = true

	ai_providers = [
		{
			provider_id = pangolin_ai_provider.models.id
		},
	]

	ai_models = []
}
`, testURL, testToken, testOrgID, providerName, apiKey, name, subdomain)
}

// testAccResourceConfigInferenceAiModelsListTypeMismatch restores the select
// attachment and asks for list_type "block" on a model whose provider-catalog
// entry is "allow": the server pins list_type to the catalog entry and must
// reject the write.
func testAccResourceConfigInferenceAiModelsListTypeMismatch(name, subdomain, providerName, apiKey string) string {
	return fmt.Sprintf(`
provider "pangolin" {
	base_url = %[1]q
	token    = %[2]q
}

resource "pangolin_ai_provider" "models" {
	org_id       = %[3]q
	name         = %[4]q
	type         = "openai"
	api_key      = %[5]q
	upstream_url = "https://api.openai.com/v1"
	enabled      = true
}

resource "pangolin_ai_model" "allowed" {
	provider_id = pangolin_ai_provider.models.id
	model_key   = "gpt-4o"
	name        = "GPT-4o"
	list_type   = "allow"
}

resource "pangolin_ai_model" "denied" {
	provider_id = pangolin_ai_provider.models.id
	model_key   = "o1"
	name        = "o1"
	list_type   = "block"
}

resource "pangolin_resource" "test" {
	org_id    = %[3]q
	name      = %[6]q
	mode      = "inference"
	subdomain = %[7]q
	domain_id = "local"
	enabled   = true

	ai_providers = [
		{
			provider_id = pangolin_ai_provider.models.id
			access_mode = "select"
		},
	]

	ai_models = [
		{
			model_id  = pangolin_ai_model.allowed.id
			list_type = "block"
		},
	]
}
`, testURL, testToken, testOrgID, providerName, apiKey, name, subdomain)
}

// testAccResourceConfigInferenceAiDrift is the drift fixture: a select
// attachment carrying two catalog models, an inherit attachment, and the
// selection. Every drift and recovery step re-applies this identical config;
// only the state checks differ.
func testAccResourceConfigInferenceAiDrift(name, subdomain, selectProvider, inheritProvider, apiKey string) string {
	return fmt.Sprintf(`
provider "pangolin" {
	base_url = %[1]q
	token    = %[2]q
}

resource "pangolin_ai_provider" "select" {
	org_id       = %[3]q
	name         = %[4]q
	type         = "openai"
	api_key      = %[6]q
	upstream_url = "https://api.openai.com/v1"
	enabled      = true
}

resource "pangolin_ai_provider" "inherit" {
	org_id       = %[3]q
	name         = %[5]q
	type         = "openai"
	api_key      = %[6]q
	upstream_url = "https://api.openai.com/v1"
	enabled      = true
}

resource "pangolin_ai_model" "allowed" {
	provider_id = pangolin_ai_provider.select.id
	model_key   = "gpt-4o"
	name        = "GPT-4o"
	list_type   = "allow"
}

resource "pangolin_ai_model" "denied" {
	provider_id = pangolin_ai_provider.select.id
	model_key   = "o1"
	name        = "o1"
	list_type   = "block"
}

resource "pangolin_resource" "test" {
	org_id    = %[3]q
	name      = %[7]q
	mode      = "inference"
	subdomain = %[8]q
	domain_id = "local"
	enabled   = true

	ai_providers = [
		{
			provider_id = pangolin_ai_provider.select.id
			access_mode = "select"
		},
		{
			provider_id = pangolin_ai_provider.inherit.id
		},
	]

	ai_models = [
		{
			model_id  = pangolin_ai_model.allowed.id
			list_type = "allow"
		},
		{
			model_id  = pangolin_ai_model.denied.id
			list_type = "block"
		},
	]
}
`, testURL, testToken, testOrgID, selectProvider, inheritProvider, apiKey, name, subdomain)
}
