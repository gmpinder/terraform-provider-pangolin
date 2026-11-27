package provider

import (
	"fmt"
	"testing"

	"github.com/gmpinder/terraform-provider-pangolin/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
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
	// Verify API is reachable
	c := client.NewClient(testURL, testToken)
	_, err := c.ListSites(testOrgID)
	if err != nil {
		t.Fatalf("API unreachable or invalid credentials: %v", err)
	}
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
					return fmt.Errorf("%q survived destroy: %s", key, err)
				}
			}
		}

		return nil
	}
}

// testAccDeleteOutOfBand simulates a non-Terraform actor deleting the object
// addressed by resourceName, so the next plan must tolerate a Read that finds
// nothing and destroy must tolerate a DELETE that answers 404. The issueDelete
// callback receives that entry's id and attributes and issues the object
// specific request.
func testAccDeleteOutOfBand(typeName string, resourceName string, issueDelete func(id string, attributes map[string]string) error) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		for _, module := range s.Modules {
			for key, objectState := range module.Resources {
				if key != resourceName || objectState.Type != typeName {
					continue
				}

				if objectState.Primary == nil {
					return fmt.Errorf("%q has no primary state instance", resourceName)
				}

				return issueDelete(objectState.Primary.ID, objectState.Primary.Attributes)
			}
		}

		return fmt.Errorf("no %s entry %q found in state", typeName, resourceName)
	}
}
