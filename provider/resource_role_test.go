package provider

import (
	"context"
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

func TestAccRole_Basic(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("Acceptance tests skipped unless env 'TF_ACC' set")
	}

	// The role name and description embed a random token so parallel runs
	// never share the fixture identity.
	rName := testRandToken()
	name := fmt.Sprintf("Test Role %s", rName)
	description := fmt.Sprintf("Test Description %s", rName)
	updatedName := fmt.Sprintf("Updated Role %s", rName)
	updatedDescription := fmt.Sprintf("Updated Description %s", rName)

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Create and Read testing
			{
				//
				Config: testAccRoleConfig(name, description),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("pangolin_role.test", tfjsonpath.New("name"), knownvalue.StringExact(name)),
					statecheck.ExpectKnownValue("pangolin_role.test", tfjsonpath.New("description"), knownvalue.StringExact(description)),
					statecheck.ExpectKnownValue("pangolin_role.test", tfjsonpath.New("id"), knownvalue.NotNull()),
				},
			},
			// Update and Read testing
			{
				//
				Config: testAccRoleConfig(updatedName, updatedDescription),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("pangolin_role.test", tfjsonpath.New("name"), knownvalue.StringExact(updatedName)),
					statecheck.ExpectKnownValue("pangolin_role.test", tfjsonpath.New("description"), knownvalue.StringExact(updatedDescription)),
				},
			},
			// Delete testing automatically occurs in TestCase
		},
	})
}

func testAccRoleConfig(name, description string) string {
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
`, testURL, testToken, testOrgID, name, description)
}

// testAccRoleDisappearsChecks asserts the role's attributes for the role named
// name. The out-of-band delete is added only by the step that expects a
// non-empty plan afterwards.
func testAccRoleDisappearsChecks(name, description string) []statecheck.StateCheck {
	return []statecheck.StateCheck{
		//
		// The name and description below must match testAccRoleConfig's
		// arguments in the TestAccRole_Disappears steps.
		//
		statecheck.ExpectKnownValue("pangolin_role.test", tfjsonpath.New("name"), knownvalue.StringExact(name)),
		statecheck.ExpectKnownValue("pangolin_role.test", tfjsonpath.New("description"), knownvalue.StringExact(description)),
		statecheck.ExpectKnownValue("pangolin_role.test", tfjsonpath.New("id"), knownvalue.NotNull()),
	}
}

// testAccDeleteRoleOutOfBand issues the DELETE a non-Terraform actor would
// issue for the role held in state: the org the role belongs to and the
// role's own id. The client already embeds the replacement-role workaround.
func testAccDeleteRoleOutOfBand(ctx context.Context, id string, attributes map[string]string) error {
	own, err := strconv.ParseInt(id, 10, 64)
	if err != nil {
		return fmt.Errorf("role id %q is not an integer", id)
	}

	orgID := attributes["org_id"]
	if orgID == "" {
		return fmt.Errorf("role %q has no org_id in state", id)
	}

	return client.NewClient(testURL, testToken).DeleteRole(ctx, orgID, int(own))
}

// The out-of-band delete proves Read removes state and that CheckDestroy must
// tolerate a DELETE answering 404.
func TestAccRole_Disappears(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("Acceptance tests skipped unless env 'TF_ACC' set")
	}

	// The role name and description embed a random token so parallel runs
	// never share the fixture identity.
	rName := testRandToken()
	name := fmt.Sprintf("Disappears Role %s", rName)
	description := fmt.Sprintf("Disappears Description %s", rName)

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				// Create and Read testing. The out-of-band delete in the state
				// checks makes this step's final plan non-empty: the role must
				// be recreated. Disappears scenario:
				// https://developer.hashicorp.com/terraform/plugin/testing/testing-patterns#disappears-scenario
				//
				// The name and description below must match testAccRoleDisappearsChecks.
				//
				Config: testAccRoleConfig(name, description),
				ConfigStateChecks: append(testAccRoleDisappearsChecks(name, description),
					testAccDeleteOutOfBandStateCheck("pangolin_role", "pangolin_role.test", testAccDeleteRoleOutOfBand),
				),
				ExpectNonEmptyPlan: true,
			},
			{
				// Recreate the role the out-of-band delete removed, exercising the
				// Read not-found path.
				Config:            testAccRoleConfig(name, description),
				ConfigStateChecks: testAccRoleDisappearsChecks(name, description),
			},
		},
		// Destroy testing: the role must be verifiably absent from the API
		// afterwards, and a second DELETE answering 404 must not fail.
		CheckDestroy: testAccCheckGoneAfterDestroy("pangolin_role", testAccCheckRoleGone),
	})
}

// testAccCheckRoleGone asks the API for the role and returns nil only when the
// lookup answers not-found, proving destroy actually removed it.
func testAccCheckRoleGone(id string, attributes map[string]string) error {
	own, err := strconv.ParseInt(id, 10, 64)
	if err != nil {
		return fmt.Errorf("role id %q is not an integer", id)
	}

	orgID := attributes["org_id"]
	if orgID == "" {
		return fmt.Errorf("role %q has no org_id in state", id)
	}

	c := client.NewClient(testURL, testToken)
	if _, err := c.GetRole(context.Background(), orgID, int(own)); err == nil {
		return fmt.Errorf("role %q still exists on the API", id)
	} else if !client.IsNotFound(err) {
		return err
	}

	return nil
}
