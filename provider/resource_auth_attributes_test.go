// Write-only authentication contract tests for pangolin_resource. The three
// write-only attributes — pin_code_wo, passcode_wo, and basic_auth_wo — carry
// access methods whose secrets no API endpoint ever returns: the signed-off
// examples (examples/resources/pangolin_resource/resource_auth_pin_code.tf,
// resource_auth_passcode.tf, and resource_auth_basic_header.tf) are the shape
// these tests pin.
//
// The contract these tests encode:
//
//   - Write-only attributes are ALWAYS null in state and plan (the framework
//     nullifies them); only the companion *_wo_version ints — regular optional
//     attributes — land in state.
//   - Create applies every configured write-only value. Update re-applies a
//     method ONLY when its *_wo_version differs from prior state: the provider
//     re-POSTs the config value, or clears it (POST null) when the write-only
//     value is absent from config. Changing a write-only value without bumping
//     its version is a documented no-op and is deliberately not tested here:
//     it produces an empty plan, which the harness treats awkwardly.
//   - The secrets are never returned, so existence is asserted through the
//     resource's inline policy: GET /resource/{id} yields
//     defaultResourcePolicyId, and GET /resource-policy/{policyId} yields the
//     PincodeID, PasswordID, and HeaderAuth attachment ids — set means
//     non-nil, cleared means nil.
//   - Every set is a server-side delete+insert (pangolin setResourcePincode.ts,
//     setResourcePassword.ts, and setResourceHeaderAuth.ts), so a
//     version-bump re-set mints a NEW attachment id. Each lifecycle test
//     captures the id in one step's API check and asserts the change in the
//     next (closure variables across steps within one TestCase).
//
// CLI note: write-only attributes require Terraform/OpenTofu 1.11+. The
// harness prefers the installed CLI (TF_CLI) and otherwise downloads
// Terraform; an older CLI fails these tests at plan time with an
// unsupported-attribute error rather than a provider defect. No version gate
// is added without evidence of the installed CLI's behavior.

package provider

import (
	"context"
	"fmt"
	"os"
	"regexp"
	"testing"

	"github.com/gmpinder/terraform-provider-pangolin/internal/client"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
)

// testAccResourceAuthInlinePolicy reads the resource's inline access policy —
// the only place the API exposes the write-only auth methods' attachment ids,
// because no endpoint returns the secrets themselves. GET /resource/{resID}
// yields defaultResourcePolicyId; GET /resource-policy/{policyID} yields the
// PincodeID, PasswordID, and HeaderAuth attachments (nil while the method is
// unset). Fetch failures name the endpoint they came from.
func testAccResourceAuthInlinePolicy(ctx context.Context, c *client.Client, resID int64) (*client.ResourcePolicy, error) {
	res, err := c.GetResource(ctx, resID)
	if err != nil {
		return nil, fmt.Errorf("GET /resource/%d: %w", resID, err)
	}

	if res.DefaultResourcePolicyID == nil {
		return nil, fmt.Errorf("GET /resource/%d holds no inline access policy (defaultResourcePolicyId null)", resID)
	}

	policy, err := c.GetResourcePolicy(ctx, *res.DefaultResourcePolicyID)
	if err != nil {
		return nil, fmt.Errorf("GET /resource-policy/%d: %w", *res.DefaultResourcePolicyID, err)
	}

	return policy, nil
}

// TestAccResource_AuthPinCode pins the pin_code_wo write-only attribute:
// create applies the six-digit code (the inline policy shows the pincode
// attachment), a version-bump update with a changed code re-POSTs it and
// mints a NEW attachment id, and removing the code with a version bump POSTs
// null, leaving no attachment. State carries only the companion version int:
// pin_code_wo itself is null in every step.
func TestAccResource_AuthPinCode(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("Acceptance tests skipped unless env 'TF_ACC' set")
	}

	// The fixture identities embed a random token so parallel runs never
	// share them. The PIN codes are content, not identities, and change only
	// to exercise the re-apply path.
	rName := testRandToken()
	name := fmt.Sprintf("test-auth-pin-code-resource-%s", rName)
	subdomain := fmt.Sprintf("test-auth-pin-code-%s", rName)

	// pincodeAttachment carries the server-side pincode attachment id across
	// the steps: the version-bump re-set must replace it with a new one, and
	// the clear must remove it.
	var pincodeAttachment int64

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				// Create and Read testing: the code applies, the
				// write-only attribute stays null in state, and the
				// version int records the configured value.
				Config: testAccResourceConfigAuthPinCode(name, subdomain, "123456", 1),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("name"), knownvalue.StringExact(name)),
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("id"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("pin_code_wo"), knownvalue.Null()),
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("pin_code_wo_version"), knownvalue.Int64Exact(1)),
					testAccResourceAPIStateCheck("pangolin_resource", "pangolin_resource.test", func(ctx context.Context, c *client.Client, id int64) error {
						policy, err := testAccResourceAuthInlinePolicy(ctx, c, id)
						if err != nil {
							return err
						}

						if policy.PincodeID == nil {
							return fmt.Errorf("inline policy of resource %d holds no pincode attachment after create set pin_code_wo (expected a non-null pincodeId)", id)
						}

						pincodeAttachment = *policy.PincodeID
						return nil
					}),
				},
			},
			{
				// Update and Read testing: a changed code with a bumped
				// version re-POSTs the new value. The server deletes and
				// re-inserts the attachment, so the id must differ from
				// the one captured above.
				Config: testAccResourceConfigAuthPinCode(name, subdomain, "654321", 2),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("pin_code_wo"), knownvalue.Null()),
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("pin_code_wo_version"), knownvalue.Int64Exact(2)),
					testAccResourceAPIStateCheck("pangolin_resource", "pangolin_resource.test", func(ctx context.Context, c *client.Client, id int64) error {
						policy, err := testAccResourceAuthInlinePolicy(ctx, c, id)
						if err != nil {
							return err
						}

						if policy.PincodeID == nil {
							return fmt.Errorf("inline policy of resource %d lost its pincode attachment on the version-bump re-set", id)
						}

						if *policy.PincodeID == pincodeAttachment {
							return fmt.Errorf("inline policy of resource %d still holds pincode attachment %d after the version-bump re-set: every set is a server-side delete+insert (pangolin setResourcePincode.ts), so re-POSTing the changed code must mint a new attachment id", id, *policy.PincodeID)
						}

						pincodeAttachment = *policy.PincodeID
						return nil
					}),
				},
			},
			{
				// Update and Read testing: the code leaves the config and
				// the version bumps, so Update must POST null and the
				// attachment must be gone.
				Config: testAccResourceConfigAuthPinCodeCleared(name, subdomain, 3),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("pin_code_wo"), knownvalue.Null()),
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("pin_code_wo_version"), knownvalue.Int64Exact(3)),
					testAccResourceAPIStateCheck("pangolin_resource", "pangolin_resource.test", func(ctx context.Context, c *client.Client, id int64) error {
						policy, err := testAccResourceAuthInlinePolicy(ctx, c, id)
						if err != nil {
							return err
						}

						if policy.PincodeID != nil {
							return fmt.Errorf("inline policy of resource %d still holds pincode attachment %d after the version-bump clear POSTed null (expected pincodeId null)", id, *policy.PincodeID)
						}

						return nil
					}),
				},
			},
		},
		// Destroy testing: the resource must be verifiably absent from the
		// API afterwards.
		CheckDestroy: testAccCheckGoneAfterDestroy("pangolin_resource", testAccCheckResourceGone),
	})
}

// TestAccResource_AuthPasscode pins the passcode_wo write-only attribute with
// the same lifecycle as TestAccResource_AuthPinCode: create applies the
// passcode (the inline policy shows the password attachment), a
// version-bump update with a changed passcode re-POSTs it and mints a NEW
// attachment id, and removing the passcode with a version bump POSTs null.
// passcode_wo itself is null in every step; only the version int lands in
// state.
func TestAccResource_AuthPasscode(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("Acceptance tests skipped unless env 'TF_ACC' set")
	}

	// The fixture identities embed a random token so parallel runs never
	// share them. The passcodes are content, not identities, and change only
	// to exercise the re-apply path.
	rName := testRandToken()
	name := fmt.Sprintf("test-auth-passcode-resource-%s", rName)
	subdomain := fmt.Sprintf("test-auth-passcode-%s", rName)

	// passwordAttachment carries the server-side password attachment id
	// across the steps, exactly like pincodeAttachment above.
	var passwordAttachment int64

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				// Create and Read testing: the passcode applies, the
				// write-only attribute stays null in state, and the
				// version int records the configured value.
				Config: testAccResourceConfigAuthPasscode(name, subdomain, "test-passcode", 1),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("name"), knownvalue.StringExact(name)),
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("id"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("passcode_wo"), knownvalue.Null()),
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("passcode_wo_version"), knownvalue.Int64Exact(1)),
					testAccResourceAPIStateCheck("pangolin_resource", "pangolin_resource.test", func(ctx context.Context, c *client.Client, id int64) error {
						policy, err := testAccResourceAuthInlinePolicy(ctx, c, id)
						if err != nil {
							return err
						}

						if policy.PasswordID == nil {
							return fmt.Errorf("inline policy of resource %d holds no password attachment after create set passcode_wo (expected a non-null passwordId)", id)
						}

						passwordAttachment = *policy.PasswordID
						return nil
					}),
				},
			},
			{
				// Update and Read testing: a changed passcode with a
				// bumped version re-POSTs the new value, and the
				// delete+insert must mint a new attachment id.
				Config: testAccResourceConfigAuthPasscode(name, subdomain, "test-passcode-updated", 2),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("passcode_wo"), knownvalue.Null()),
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("passcode_wo_version"), knownvalue.Int64Exact(2)),
					testAccResourceAPIStateCheck("pangolin_resource", "pangolin_resource.test", func(ctx context.Context, c *client.Client, id int64) error {
						policy, err := testAccResourceAuthInlinePolicy(ctx, c, id)
						if err != nil {
							return err
						}

						if policy.PasswordID == nil {
							return fmt.Errorf("inline policy of resource %d lost its password attachment on the version-bump re-set", id)
						}

						if *policy.PasswordID == passwordAttachment {
							return fmt.Errorf("inline policy of resource %d still holds password attachment %d after the version-bump re-set: every set is a server-side delete+insert (pangolin setResourcePassword.ts), so re-POSTing the changed passcode must mint a new attachment id", id, *policy.PasswordID)
						}

						passwordAttachment = *policy.PasswordID
						return nil
					}),
				},
			},
			{
				// Update and Read testing: the passcode leaves the config
				// and the version bumps, so Update must POST null and the
				// attachment must be gone.
				Config: testAccResourceConfigAuthPasscodeCleared(name, subdomain, 3),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("passcode_wo"), knownvalue.Null()),
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("passcode_wo_version"), knownvalue.Int64Exact(3)),
					testAccResourceAPIStateCheck("pangolin_resource", "pangolin_resource.test", func(ctx context.Context, c *client.Client, id int64) error {
						policy, err := testAccResourceAuthInlinePolicy(ctx, c, id)
						if err != nil {
							return err
						}

						if policy.PasswordID != nil {
							return fmt.Errorf("inline policy of resource %d still holds password attachment %d after the version-bump clear POSTed null (expected passwordId null)", id, *policy.PasswordID)
						}

						return nil
					}),
				},
			},
		},
		// Destroy testing: the resource must be verifiably absent from the
		// API afterwards.
		CheckDestroy: testAccCheckGoneAfterDestroy("pangolin_resource", testAccCheckResourceGone),
	})
}

// TestAccResource_AuthBasicHeader pins the basic_auth_wo write-only
// single-nested attribute: create applies the user, password, and
// extended_compatibility (the inline policy shows the header-auth attachment
// whose extendedCompability — the API's own spelling — echoes the config), a
// version-bump update with changed credentials and extended_compatibility =
// false re-POSTs all of it and mints a NEW attachment id carrying false, and
// removing the block with a version bump POSTs null. A final version-bump set
// without extended_compatibility pins the provider-side default: the omitted
// flag must be POSTed as true — the server requires all three header-auth keys
// and treats a null flag as removal, and true matches the Pangolin UI default —
// and that re-POST must mint a NEW attachment id. basic_auth_wo itself is null
// in every step; only the version int lands in state.
func TestAccResource_AuthBasicHeader(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("Acceptance tests skipped unless env 'TF_ACC' set")
	}

	// The fixture identities embed a random token so parallel runs never
	// share them. The credentials are content, not identities, and change
	// only to exercise the re-apply path.
	rName := testRandToken()
	name := fmt.Sprintf("test-auth-basic-header-resource-%s", rName)
	subdomain := fmt.Sprintf("test-auth-basic-header-%s", rName)

	// headerAuthAttachment carries the server-side header-auth attachment id
	// across the steps, exactly like pincodeAttachment above.
	var headerAuthAttachment int64

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				// Create and Read testing: the credentials apply with
				// extended compatibility on, the write-only attribute
				// stays null in state, and the version int records the
				// configured value.
				Config: testAccResourceConfigAuthBasicHeader(name, subdomain, "test-basic-user", "test-basic-password", true, 1),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("name"), knownvalue.StringExact(name)),
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("id"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("basic_auth_wo"), knownvalue.Null()),
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("basic_auth_wo_version"), knownvalue.Int64Exact(1)),
					testAccResourceAPIStateCheck("pangolin_resource", "pangolin_resource.test", func(ctx context.Context, c *client.Client, id int64) error {
						return testAccCheckResourceAuthBasicHeaderAttachedTrue(ctx, c, id, &headerAuthAttachment)
					}),
				},
			},
			{
				// Update and Read testing: changed credentials and
				// extended_compatibility = false with a bumped version
				// re-POST all of it. The delete+insert must mint a new
				// attachment id, and the stored flag must now be false.
				Config: testAccResourceConfigAuthBasicHeader(name, subdomain, "test-basic-user-updated", "test-basic-password-updated", false, 2),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("basic_auth_wo"), knownvalue.Null()),
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("basic_auth_wo_version"), knownvalue.Int64Exact(2)),
					testAccResourceAPIStateCheck("pangolin_resource", "pangolin_resource.test", func(ctx context.Context, c *client.Client, id int64) error {
						return testAccCheckResourceAuthBasicHeaderReplacedFalse(ctx, c, id, &headerAuthAttachment)
					}),
				},
			},
			{
				// Update and Read testing: the block leaves the config and
				// the version bumps, so Update must POST null and the
				// attachment must be gone.
				Config: testAccResourceConfigAuthBasicHeaderCleared(name, subdomain, 3),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("basic_auth_wo"), knownvalue.Null()),
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("basic_auth_wo_version"), knownvalue.Int64Exact(3)),
					testAccResourceAPIStateCheck("pangolin_resource", "pangolin_resource.test", testAccCheckResourceAuthBasicHeaderCleared),
				},
			},
			{
				// Update and Read testing: the block returns WITHOUT
				// extended_compatibility and the version bumps, so the
				// re-POST must land all three keys with the omitted flag
				// defaulted to true. The clear above removed the previous
				// attachment, so the delete+insert must mint a NEW id —
				// which also proves the re-POST actually happened — and
				// the policy must report extendedCompability true.
				Config: testAccResourceConfigAuthBasicHeaderFlagOmitted(name, subdomain, "test-basic-user-omitted", "test-basic-password-omitted", 4),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("basic_auth_wo"), knownvalue.Null()),
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("basic_auth_wo_version"), knownvalue.Int64Exact(4)),
					testAccResourceAPIStateCheck("pangolin_resource", "pangolin_resource.test", func(ctx context.Context, c *client.Client, id int64) error {
						return testAccCheckResourceAuthBasicHeaderOmittedDefaultTrue(ctx, c, id, &headerAuthAttachment)
					}),
				},
			},
		},
		// Destroy testing: the resource must be verifiably absent from the
		// API afterwards.
		CheckDestroy: testAccCheckGoneAfterDestroy("pangolin_resource", testAccCheckResourceGone),
	})
}

// testAccCheckResourceAuthBasicHeaderAttachedTrue asserts the create step's
// header-auth attachment: the inline policy holds one, its id is captured for
// the version-bump steps to compare against, and the stored extendedCompability
// (the API's own spelling of extendedCompatibility) is true, matching the
// config's explicit extended_compatibility = true.
func testAccCheckResourceAuthBasicHeaderAttachedTrue(ctx context.Context, c *client.Client, id int64, attachment *int64) error {
	policy, err := testAccResourceAuthInlinePolicy(ctx, c, id)
	if err != nil {
		return err
	}

	if policy.HeaderAuth == nil {
		return fmt.Errorf("inline policy of resource %d holds no header auth attachment after create set basic_auth_wo (expected a non-null headerAuth)", id)
	}

	if policy.HeaderAuth.ID == nil {
		return fmt.Errorf("header auth attachment of resource %d carries no id (expected a non-null headerAuth.id)", id)
	}

	*attachment = *policy.HeaderAuth.ID

	if policy.HeaderAuth.ExtendedCompability == nil {
		return fmt.Errorf("header auth attachment of resource %d carries no extendedCompability value (config asked for true; extendedCompability is the API's own spelling of extendedCompatibility)", id)
	}

	if !*policy.HeaderAuth.ExtendedCompability {
		return fmt.Errorf("header auth attachment of resource %d reports extendedCompability false, config asked for true", id)
	}

	return nil
}

// testAccCheckResourceAuthBasicHeaderReplacedFalse asserts the version-bump
// re-set with extended_compatibility = false: the attachment still exists but
// its id must differ from the captured one — every set is a server-side
// delete+insert (pangolin setResourceHeaderAuth.ts) — and the stored flag must
// now be false. The new id is recaptured for the steps that follow.
func testAccCheckResourceAuthBasicHeaderReplacedFalse(ctx context.Context, c *client.Client, id int64, attachment *int64) error {
	policy, err := testAccResourceAuthInlinePolicy(ctx, c, id)
	if err != nil {
		return err
	}

	if policy.HeaderAuth == nil {
		return fmt.Errorf("inline policy of resource %d lost its header auth attachment on the version-bump re-set", id)
	}

	if policy.HeaderAuth.ID == nil {
		return fmt.Errorf("header auth attachment of resource %d carries no id (expected a non-null headerAuth.id)", id)
	}

	if *policy.HeaderAuth.ID == *attachment {
		return fmt.Errorf("inline policy of resource %d still holds header auth attachment %d after the version-bump re-set: every set is a server-side delete+insert (pangolin setResourceHeaderAuth.ts), so re-POSTing the changed credentials must mint a new attachment id", id, *policy.HeaderAuth.ID)
	}

	*attachment = *policy.HeaderAuth.ID

	if policy.HeaderAuth.ExtendedCompability == nil {
		return fmt.Errorf("header auth attachment of resource %d carries no extendedCompability value (config asked for false)", id)
	}

	if *policy.HeaderAuth.ExtendedCompability {
		return fmt.Errorf("header auth attachment of resource %d reports extendedCompability true, config asked for false", id)
	}

	return nil
}

// testAccCheckResourceAuthBasicHeaderCleared asserts the version-bump clear
// POSTed null: the inline policy holds no header-auth attachment.
func testAccCheckResourceAuthBasicHeaderCleared(ctx context.Context, c *client.Client, id int64) error {
	policy, err := testAccResourceAuthInlinePolicy(ctx, c, id)
	if err != nil {
		return err
	}

	if policy.HeaderAuth != nil {
		// No id in the message: headerAuth.ID is a
		// separate pointer the server could leave
		// null, and dereferencing it here could
		// panic inside the check.
		return fmt.Errorf("inline policy of resource %d still holds a header auth attachment after the version-bump clear POSTed null (expected headerAuth null)", id)
	}

	return nil
}

// testAccCheckResourceAuthBasicHeaderOmittedDefaultTrue asserts the
// flag-omitted set: the provider must default the omitted extended_compatibility
// to true and POST all three keys — the server treats a null flag as removal
// and inserts nothing — so the attachment exists again with a NEW id (the clear
// removed the previous one, which also proves the re-POST happened) and
// extendedCompability true.
func testAccCheckResourceAuthBasicHeaderOmittedDefaultTrue(ctx context.Context, c *client.Client, id int64, attachment *int64) error {
	policy, err := testAccResourceAuthInlinePolicy(ctx, c, id)
	if err != nil {
		return err
	}

	if policy.HeaderAuth == nil {
		return fmt.Errorf("inline policy of resource %d holds no header auth attachment after the flag-omitted set: the provider must default the omitted extended_compatibility to true and POST all three keys (the server treats a null flag as removal and inserts nothing)", id)
	}

	if policy.HeaderAuth.ID == nil {
		return fmt.Errorf("header auth attachment of resource %d carries no id (expected a non-null headerAuth.id)", id)
	}

	if *policy.HeaderAuth.ID == *attachment {
		return fmt.Errorf("inline policy of resource %d still holds header auth attachment %d after the flag-omitted set: the version bump re-POSTed, and every set is a server-side delete+insert (pangolin setResourceHeaderAuth.ts), so a new attachment id must appear", id, *policy.HeaderAuth.ID)
	}

	if policy.HeaderAuth.ExtendedCompability == nil {
		return fmt.Errorf("header auth attachment of resource %d carries no extendedCompability value (config omitted extended_compatibility; the provider must default it to true)", id)
	}

	if !*policy.HeaderAuth.ExtendedCompability {
		return fmt.Errorf("header auth attachment of resource %d reports extendedCompability false, but config omitted extended_compatibility and the provider must default it to true (the Pangolin UI default)", id)
	}

	*attachment = *policy.HeaderAuth.ID
	return nil
}

// TestAccResource_AuthAllMethodsCombined pins the three write-only methods
// coexisting on one resource — the signed-off examples applied at once:
// create applies all three (the inline policy shows every attachment), and a
// version-bump update changing all three re-POSTs all three, minting a NEW
// attachment id for each. Each write-only attribute stays null in state; the
// three version ints track the config.
func TestAccResource_AuthAllMethodsCombined(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("Acceptance tests skipped unless env 'TF_ACC' set")
	}

	// The fixture identities embed a random token so parallel runs never
	// share them. The secrets are content, not identities, and change only
	// to exercise the re-apply path.
	rName := testRandToken()
	name := fmt.Sprintf("test-auth-all-resource-%s", rName)
	subdomain := fmt.Sprintf("test-auth-all-%s", rName)

	// The attachment ids carry across the steps exactly like the per-method
	// tests: the version-bump re-set must replace all three.
	var pincodeAttachment, passwordAttachment, headerAuthAttachment int64

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				// Create and Read testing: all three methods apply, every
				// write-only attribute stays null in state, and the three
				// version ints record the configured values.
				Config: testAccResourceConfigAuthAll(name, subdomain, "123456", "test-passcode", "test-basic-user", "test-basic-password", 1),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("name"), knownvalue.StringExact(name)),
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("id"), knownvalue.NotNull()),
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("pin_code_wo"), knownvalue.Null()),
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("pin_code_wo_version"), knownvalue.Int64Exact(1)),
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("passcode_wo"), knownvalue.Null()),
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("passcode_wo_version"), knownvalue.Int64Exact(1)),
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("basic_auth_wo"), knownvalue.Null()),
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("basic_auth_wo_version"), knownvalue.Int64Exact(1)),
					testAccResourceAPIStateCheck("pangolin_resource", "pangolin_resource.test", func(ctx context.Context, c *client.Client, id int64) error {
						policy, err := testAccResourceAuthInlinePolicy(ctx, c, id)
						if err != nil {
							return err
						}

						if policy.PincodeID == nil {
							return fmt.Errorf("inline policy of resource %d holds no pincode attachment after create set pin_code_wo (expected a non-null pincodeId)", id)
						}

						if policy.PasswordID == nil {
							return fmt.Errorf("inline policy of resource %d holds no password attachment after create set passcode_wo (expected a non-null passwordId)", id)
						}

						if policy.HeaderAuth == nil {
							return fmt.Errorf("inline policy of resource %d holds no header auth attachment after create set basic_auth_wo (expected a non-null headerAuth)", id)
						}

						if policy.HeaderAuth.ID == nil {
							return fmt.Errorf("header auth attachment of resource %d carries no id (expected a non-null headerAuth.id)", id)
						}

						pincodeAttachment = *policy.PincodeID
						passwordAttachment = *policy.PasswordID
						headerAuthAttachment = *policy.HeaderAuth.ID
						return nil
					}),
				},
			},
			{
				// Update and Read testing: all three secrets change and
				// all three versions bump, so all three re-POST. Each
				// delete+insert must mint a new attachment id.
				Config: testAccResourceConfigAuthAll(name, subdomain, "234567", "test-passcode-updated", "test-basic-user-updated", "test-basic-password-updated", 2),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("pin_code_wo"), knownvalue.Null()),
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("pin_code_wo_version"), knownvalue.Int64Exact(2)),
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("passcode_wo"), knownvalue.Null()),
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("passcode_wo_version"), knownvalue.Int64Exact(2)),
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("basic_auth_wo"), knownvalue.Null()),
					statecheck.ExpectKnownValue("pangolin_resource.test", tfjsonpath.New("basic_auth_wo_version"), knownvalue.Int64Exact(2)),
					testAccResourceAPIStateCheck("pangolin_resource", "pangolin_resource.test", func(ctx context.Context, c *client.Client, id int64) error {
						policy, err := testAccResourceAuthInlinePolicy(ctx, c, id)
						if err != nil {
							return err
						}

						if policy.PincodeID == nil {
							return fmt.Errorf("inline policy of resource %d lost its pincode attachment on the version-bump re-set", id)
						}

						if policy.PasswordID == nil {
							return fmt.Errorf("inline policy of resource %d lost its password attachment on the version-bump re-set", id)
						}

						if policy.HeaderAuth == nil || policy.HeaderAuth.ID == nil {
							return fmt.Errorf("inline policy of resource %d lost its header auth attachment on the version-bump re-set", id)
						}

						if *policy.PincodeID == pincodeAttachment {
							return fmt.Errorf("inline policy of resource %d still holds pincode attachment %d after the version-bump re-set: every set is a server-side delete+insert, so the re-POST must mint a new attachment id", id, *policy.PincodeID)
						}

						if *policy.PasswordID == passwordAttachment {
							return fmt.Errorf("inline policy of resource %d still holds password attachment %d after the version-bump re-set: every set is a server-side delete+insert, so the re-POST must mint a new attachment id", id, *policy.PasswordID)
						}

						if *policy.HeaderAuth.ID == headerAuthAttachment {
							return fmt.Errorf("inline policy of resource %d still holds header auth attachment %d after the version-bump re-set: every set is a server-side delete+insert, so the re-POST must mint a new attachment id", id, *policy.HeaderAuth.ID)
						}

						pincodeAttachment = *policy.PincodeID
						passwordAttachment = *policy.PasswordID
						headerAuthAttachment = *policy.HeaderAuth.ID
						return nil
					}),
				},
			},
		},
		// Destroy testing: the resource must be verifiably absent from the
		// API afterwards.
		CheckDestroy: testAccCheckGoneAfterDestroy("pangolin_resource", testAccCheckResourceGone),
	})
}

// TestAccResource_AuthValidationExpectError pins the plan-time validators for
// the three write-only attributes: a non-six-digit pin code, a passcode
// shorter than the 4-character floor, and basic_auth_wo user/password shorter
// than their 4-character floors. Each step must fail at plan time — never
// reaching apply — with the framework validator's error.
func TestAccResource_AuthValidationExpectError(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("Acceptance tests skipped unless env 'TF_ACC' set")
	}

	// The fixture identities embed a random token so parallel runs never
	// share them. Nothing applies: every step fails at plan time.
	rName := testRandToken()
	name := fmt.Sprintf("test-auth-validation-resource-%s", rName)
	subdomain := fmt.Sprintf("test-auth-validation-%s", rName)

	// Every stringvalidator diagnostic renders through the
	// terraform-plugin-framework-validators helpers, which format the detail
	// as "Attribute <path> <description>, got: <value>", so the attribute
	// path anchors each match whether the validator carries the framework's
	// default message or a house-style custom one. The length validators'
	// descriptions are fixed ("string length must be ..."), so those regexes
	// pin the description as well.
	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				// "1234567" is seven digits; the pin code contract is
				// exactly six (^\d{6}$).
				Config:      testAccResourceConfigAuthPinCodeInvalid(name, subdomain, "1234567"),
				ExpectError: regexp.MustCompile(`Attribute pin_code_wo`),
			},
			{
				// "abc" is shorter than the passcode's 4-character floor.
				Config:      testAccResourceConfigAuthPasscodeInvalid(name, subdomain, "abc"),
				ExpectError: regexp.MustCompile(`Attribute passcode_wo string length must be`),
			},
			{
				// The user is shorter than basic_auth_wo.user's
				// 4-character floor; the password is valid.
				Config:      testAccResourceConfigAuthBasicHeaderInvalid(name, subdomain, "abc", "valid-password"),
				ExpectError: regexp.MustCompile(`Attribute basic_auth_wo\.user string length must be`),
			},
			{
				// The password is shorter than basic_auth_wo.password's
				// 4-character floor; the user is valid.
				Config:      testAccResourceConfigAuthBasicHeaderInvalid(name, subdomain, "valid-user", "abc"),
				ExpectError: regexp.MustCompile(`Attribute basic_auth_wo\.password string length must be`),
			},
		},
	})
}

// testAccResourceConfigAuthPinCode is the http fixture with pin_code_wo set
// to pincode and the companion version int at version.
func testAccResourceConfigAuthPinCode(name, subdomain, pincode string, version int) string {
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

    pin_code_wo         = %[6]q
    pin_code_wo_version = %[7]d
}
`, testURL, testToken, testOrgID, name, subdomain, pincode, version)
}

// testAccResourceConfigAuthPinCodeCleared is the same fixture with pin_code_wo
// absent from the config and the version int bumped to version: the
// version-bump clear the provider must turn into a POST of null.
func testAccResourceConfigAuthPinCodeCleared(name, subdomain string, version int) string {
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
    pin_code_wo_version = %[6]d
}
`, testURL, testToken, testOrgID, name, subdomain, version)
}

// testAccResourceConfigAuthPasscode is the http fixture with passcode_wo set
// to passcode and the companion version int at version.
func testAccResourceConfigAuthPasscode(name, subdomain, passcode string, version int) string {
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

    passcode_wo         = %[6]q
    passcode_wo_version = %[7]d
}
`, testURL, testToken, testOrgID, name, subdomain, passcode, version)
}

// testAccResourceConfigAuthPasscodeCleared is the same fixture with
// passcode_wo absent from the config and the version int bumped to version.
func testAccResourceConfigAuthPasscodeCleared(name, subdomain string, version int) string {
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
    passcode_wo_version = %[6]d
}
`, testURL, testToken, testOrgID, name, subdomain, version)
}

// testAccResourceConfigAuthBasicHeader is the http fixture with basic_auth_wo
// set to the user/password pair and the extended_compatibility flag, plus the
// companion version int at version. The block shape mirrors
// examples/resources/pangolin_resource/resource_auth_basic_header.tf.
func testAccResourceConfigAuthBasicHeader(name, subdomain, user, password string, extendedCompatibility bool, version int) string {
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

    basic_auth_wo = {
        user                   = %[6]q
        password               = %[7]q
        extended_compatibility = %[8]t
    }
    basic_auth_wo_version = %[9]d
}
`, testURL, testToken, testOrgID, name, subdomain, user, password, extendedCompatibility, version)
}

// testAccResourceConfigAuthBasicHeaderCleared is the same fixture with
// basic_auth_wo absent from the config and the version int bumped to version.
func testAccResourceConfigAuthBasicHeaderCleared(name, subdomain string, version int) string {
	return fmt.Sprintf(`
provider "pangolin" {
    base_url = %[1]q
    token    = %[2]q
}

resource "pangolin_resource" "test" {
    org_id                = %[3]q
    name                  = %[4]q
    mode                  = "http"
    subdomain             = %[5]q
    domain_id             = "local"
    basic_auth_wo_version = %[6]d
}
`, testURL, testToken, testOrgID, name, subdomain, version)
}

// testAccResourceConfigAuthBasicHeaderFlagOmitted is the same fixture with
// basic_auth_wo set to the user/password pair but WITHOUT
// extended_compatibility: the provider must resolve the omitted flag to true
// provider-side and POST all three keys, because the server requires all three
// and treats a null extendedCompatibility as removal. The companion version
// int sits at version.
func testAccResourceConfigAuthBasicHeaderFlagOmitted(name, subdomain, user, password string, version int) string {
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

    basic_auth_wo = {
        user     = %[6]q
        password = %[7]q
    }
    basic_auth_wo_version = %[8]d
}
`, testURL, testToken, testOrgID, name, subdomain, user, password, version)
}

// testAccResourceConfigAuthAll is the http fixture with all three write-only
// methods configured at once — the signed-off examples coexisting — each
// companion version int at version. extended_compatibility stays true here;
// the false variant is pinned by TestAccResource_AuthBasicHeader.
func testAccResourceConfigAuthAll(name, subdomain, pincode, passcode, user, password string, version int) string {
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

    pin_code_wo         = %[6]q
    pin_code_wo_version = %[7]d

    passcode_wo         = %[8]q
    passcode_wo_version = %[9]d

    basic_auth_wo = {
        user                   = %[10]q
        password               = %[11]q
        extended_compatibility = true
    }
    basic_auth_wo_version = %[12]d
}
`, testURL, testToken, testOrgID, name, subdomain, pincode, version, passcode, version, user, password, version)
}

// testAccResourceConfigAuthPinCodeInvalid is the http fixture with a
// pin_code_wo that violates the exactly-six-digits contract. The companion
// version int is valid so the pin code validator is the only failure.
func testAccResourceConfigAuthPinCodeInvalid(name, subdomain, pincode string) string {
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

    pin_code_wo         = %[6]q
    pin_code_wo_version = 1
}
`, testURL, testToken, testOrgID, name, subdomain, pincode)
}

// testAccResourceConfigAuthPasscodeInvalid is the http fixture with a
// passcode_wo that violates the 4-100 character contract.
func testAccResourceConfigAuthPasscodeInvalid(name, subdomain, passcode string) string {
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

    passcode_wo         = %[6]q
    passcode_wo_version = 1
}
`, testURL, testToken, testOrgID, name, subdomain, passcode)
}

// testAccResourceConfigAuthBasicHeaderInvalid is the http fixture with a
// basic_auth_wo whose user or password violates the 4-100 character contract:
// the caller passes the intended user and password, one of them short.
func testAccResourceConfigAuthBasicHeaderInvalid(name, subdomain, user, password string) string {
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

    basic_auth_wo = {
        user                   = %[6]q
        password               = %[7]q
        extended_compatibility = true
    }
    basic_auth_wo_version = 1
}
`, testURL, testToken, testOrgID, name, subdomain, user, password)
}
