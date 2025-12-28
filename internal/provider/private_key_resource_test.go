package provider

import (
	"fmt"
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/compare"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
)

func TestAccPrivateKeyResource(t *testing.T) {
	idDiff := statecheck.CompareValue(compare.ValuesDiffer())
	idDiff.AddStateValue("wireguard_private_key.test", tfjsonpath.New("id"))
	idDiff.AddStateValue("wireguard_private_key.test", tfjsonpath.New("id"))

	keyRegex := regexp.MustCompile(`^[A-Za-z0-9+/]{43}=$`)
	idRegex := regexp.MustCompile(`^[0-9a-f]{32}$`)

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccPrivateKeyResourceConfig("one", "r1"),
				ConfigStateChecks: []statecheck.StateCheck{
					idDiff,
					statecheck.ExpectKnownValue(
						"wireguard_private_key.test",
						tfjsonpath.New("id"),
						knownvalue.StringRegexp(idRegex),
					),
					statecheck.ExpectKnownValue(
						"wireguard_private_key.test",
						tfjsonpath.New("private_key"),
						knownvalue.StringRegexp(keyRegex),
					),
					statecheck.ExpectKnownValue(
						"wireguard_private_key.test",
						tfjsonpath.New("public_key"),
						knownvalue.StringRegexp(keyRegex),
					),
					statecheck.ExpectSensitiveValue(
						"wireguard_private_key.test",
						tfjsonpath.New("private_key"),
					),
					statecheck.CompareValuePairs(
						"wireguard_private_key.test",
						tfjsonpath.New("public_key"),
						"terraform_data.derived",
						tfjsonpath.New("output"),
						compare.ValuesSame(),
					),
				},
			},
			{
				Config: testAccPrivateKeyResourceConfig("two", "r1"),
				ConfigStateChecks: []statecheck.StateCheck{
					idDiff,
				},
			},
		},
	})
}

func testAccPrivateKeyResourceConfig(keeperValue string, rotation string) string {
	return fmt.Sprintf(`
resource "wireguard_private_key" "test" {
  keepers = {
    purpose = %[1]q
  }
  rotation = %[2]q
}

resource "terraform_data" "derived" {
  input = provider::wireguard::public_key(wireguard_private_key.test.private_key)
}
`, keeperValue, rotation)
}
