package privatekey_test

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/compare"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"

	"github.com/eyebrowkang/terraform-provider-wireguard/internal/acctest"
	"github.com/eyebrowkang/terraform-provider-wireguard/internal/wgkey"
)

const address = "wireguard_private_key.test"

var privateKey = tfjsonpath.New("private_key")

func config(keepers string) string {
	if keepers == "" {
		return `resource "wireguard_private_key" "test" {}`
	}
	return fmt.Sprintf(`
resource "wireguard_private_key" "test" {
  keepers = %s
}
`, keepers)
}

// importID returns the private key in the state: the import ID.
func importID(s *terraform.State) (string, error) {
	return s.RootModule().Resources[address].Primary.Attributes["private_key"], nil
}

// publicKeyOfPrivateKey checks that the public key in the state is the private key's.
func publicKeyOfPrivateKey(s *terraform.State) error {
	attributes := s.RootModule().Resources[address].Primary.Attributes
	k, err := wgkey.Parse(attributes["private_key"])
	if err != nil {
		return err
	}
	if got, want := attributes["public_key"], k.PublicKey().String(); got != want {
		return fmt.Errorf("public_key = %s, want %s", got, want)
	}
	return nil
}

func expectAction(action plancheck.ResourceActionType) resource.ConfigPlanChecks {
	return resource.ConfigPlanChecks{
		PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(address, action)},
	}
}

func TestAccPrivateKey(t *testing.T) {
	// The key stays the same in steps 1 and 2, changes in step 3, and stays the same from
	// then on.
	first := statecheck.CompareValue(compare.ValuesSame())
	replaced := statecheck.CompareValue(compare.ValuesDiffer())
	then := statecheck.CompareValue(compare.ValuesSame())

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: config(`{ rotation = "1" }`),
				ConfigStateChecks: []statecheck.StateCheck{
					first.AddStateValue(address, privateKey),
					statecheck.ExpectKnownValue(address, privateKey, knownvalue.StringRegexp(acctest.KeyRegexp)),
					statecheck.ExpectSensitiveValue(address, privateKey),
					statecheck.ExpectKnownValue(address, tfjsonpath.New("keepers"),
						knownvalue.MapExact(map[string]knownvalue.Check{"rotation": knownvalue.StringExact("1")})),
				},
				Check: publicKeyOfPrivateKey,
			},
			{
				// The same keepers: nothing changes.
				Config: config(`{ rotation = "1" }`),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					first.AddStateValue(address, privateKey),
					replaced.AddStateValue(address, privateKey),
				},
			},
			{
				// Other keepers: a new key.
				Config:           config(`{ rotation = "2" }`),
				ConfigPlanChecks: expectAction(plancheck.ResourceActionReplace),
				ConfigStateChecks: []statecheck.StateCheck{
					replaced.AddStateValue(address, privateKey),
					then.AddStateValue(address, privateKey),
				},
				Check: publicKeyOfPrivateKey,
			},
			{
				// Removing the keepers keeps the key.
				Config:           config(""),
				ConfigPlanChecks: expectAction(plancheck.ResourceActionUpdate),
				ConfigStateChecks: []statecheck.StateCheck{
					then.AddStateValue(address, privateKey),
					statecheck.ExpectKnownValue(address, tfjsonpath.New("keepers"), knownvalue.Null()),
				},
			},
			{
				// Setting keepers where there were none keeps the key.
				Config:           config(`{ rotation = "3" }`),
				ConfigPlanChecks: expectAction(plancheck.ResourceActionUpdate),
				ConfigStateChecks: []statecheck.StateCheck{
					then.AddStateValue(address, privateKey),
				},
			},
			{
				ResourceName:                         address,
				ImportState:                          true,
				ImportStateIdFunc:                    importID,
				ImportStateVerify:                    true,
				ImportStateVerifyIdentifierAttribute: "public_key",
				ImportStateVerifyIgnore:              []string{"keepers"},
			},
			{
				// An import block, with a configuration without keepers: the plan is only the
				// import.
				Config:            config(""),
				ResourceName:      address,
				ImportState:       true,
				ImportStateKind:   resource.ImportBlockWithID,
				ImportStateIdFunc: importID,
			},
			{
				ResourceName:  address,
				ImportState:   true,
				ImportStateId: "AAAA",
				ExpectError:   acctest.ErrorRegexp("The import ID must be a WireGuard private key: a key is 44 characters of Base64, got 4 characters."),
			},
		},
	})
}

// Keepers that are unknown at plan time replace the key: their new values may differ.
func TestAccPrivateKeyUnknownKeepers(t *testing.T) {
	keyChanges := statecheck.CompareValue(compare.ValuesDiffer())
	cfg := func(trigger string) string {
		return fmt.Sprintf(`
resource "terraform_data" "trigger" {
  triggers_replace = %q
}

resource "wireguard_private_key" "test" {
  keepers = { trigger = terraform_data.trigger.id }
}
`, trigger)
	}

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:            cfg("1"),
				ConfigStateChecks: []statecheck.StateCheck{keyChanges.AddStateValue(address, privateKey)},
			},
			{
				Config:            cfg("2"),
				ConfigPlanChecks:  expectAction(plancheck.ResourceActionReplace),
				ConfigStateChecks: []statecheck.StateCheck{keyChanges.AddStateValue(address, privateKey)},
			},
		},
	})
}

// Upgrading from 0.1.0 keeps the keys: the rotation moves into the keepers, and empty
// keepers become none.
func TestAccPrivateKeyUpgradeFromV010(t *testing.T) {
	const before = `
resource "wireguard_private_key" "test" {
  keepers  = { purpose = "server" }
  rotation = "2025-12"
}

resource "wireguard_private_key" "empty" {
  keepers = {}
}
`
	const after = `
resource "wireguard_private_key" "test" {
  keepers = { purpose = "server", rotation = "2025-12" }
}

resource "wireguard_private_key" "empty" {}
`
	same := statecheck.CompareValue(compare.ValuesSame())
	sameEmpty := statecheck.CompareValue(compare.ValuesSame())

	resource.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				ExternalProviders: acctest.V010,
				Config:            before,
				ConfigStateChecks: []statecheck.StateCheck{
					same.AddStateValue(address, privateKey),
					sameEmpty.AddStateValue("wireguard_private_key.empty", privateKey),
				},
			},
			{
				ProtoV6ProviderFactories: acctest.ProviderFactories,
				Config:                   after,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
				ConfigStateChecks: []statecheck.StateCheck{
					same.AddStateValue(address, privateKey),
					sameEmpty.AddStateValue("wireguard_private_key.empty", privateKey),
					statecheck.ExpectKnownValue(address, tfjsonpath.New("keepers"), knownvalue.MapExact(map[string]knownvalue.Check{
						"purpose":  knownvalue.StringExact("server"),
						"rotation": knownvalue.StringExact("2025-12"),
					})),
					statecheck.ExpectKnownValue("wireguard_private_key.empty", tfjsonpath.New("keepers"), knownvalue.Null()),
				},
				Check: publicKeyOfPrivateKey,
			},
		},
	})
}

func TestAccPrivateKeyValidation(t *testing.T) {
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:      config("{}"),
				ExpectError: acctest.ErrorRegexp("Attribute keepers map must contain at least 1 elements"),
			},
		},
	})
}

func TestAccPrivateKeyExample(t *testing.T) {
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProviderFactories,
		Steps: []resource.TestStep{
			{Config: acctest.Example(t, "resources/wireguard_private_key/resource.tf")},
		},
	})
}
