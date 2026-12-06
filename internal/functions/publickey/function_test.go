package publickey_test

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/compare"
	"github.com/hashicorp/terraform-plugin-testing/config"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"

	"github.com/eyebrowkang/terraform-provider-wireguard/internal/acctest"
)

// The X25519 test vector of RFC 7748, section 6.1, which wg pubkey gives too.
const (
	rfcPrivate = "dwdtCnMYpX08FsFyUbJmRd9ML4frwJkqsXf7pR25LCo="
	rfcPublic  = "hSDwCYkwp1R0i33ctD73Wg2/Og0mOBr066SpjqqbTmo="
)

func output(argument string) string {
	return fmt.Sprintf(`
output "public_key" {
  value = provider::wireguard::public_key(%s)
}
`, argument)
}

func TestAccPublicKey(t *testing.T) {
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: output(fmt.Sprintf("%q", rfcPrivate)),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownOutputValue("public_key", knownvalue.StringExact(rfcPublic)),
				},
			},
			{
				// A trailing line break, as in a key file.
				Config: output(fmt.Sprintf("%q", rfcPrivate+"\n")),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownOutputValue("public_key", knownvalue.StringExact(rfcPublic)),
				},
			},
			{
				Config:      output(`"AAAA"`),
				ExpectError: acctest.ErrorRegexp("Invalid private key: a key is 44 characters of Base64, got 4 characters"),
			},
			{
				// The error doesn't repeat the key.
				Config:      output(fmt.Sprintf("%q", rfcPrivate[:42]+"r=")),
				ExpectError: acctest.ErrorRegexp("Invalid private key: invalid Base64: illegal base64 data at input byte 43"),
			},
		},
	})
}

// The function gives a wireguard_private_key's public key.
func TestAccPublicKeyOfResource(t *testing.T) {
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: `
resource "wireguard_private_key" "test" {}

resource "terraform_data" "public_key" {
  input = provider::wireguard::public_key(wireguard_private_key.test.private_key)
}
`,
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.CompareValuePairs(
						"wireguard_private_key.test", tfjsonpath.New("public_key"),
						"terraform_data.public_key", tfjsonpath.New("output"),
						compare.ValuesSame(),
					),
				},
			},
		},
	})
}

func TestAccPublicKeyExample(t *testing.T) {
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: acctest.ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:          acctest.Example(t, "functions/public_key/function.tf"),
				ConfigVariables: config.Variables{"server_private_key": config.StringVariable(rfcPrivate)},
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownOutputValue("server_public_key", knownvalue.StringExact(rfcPublic)),
				},
			},
		},
	})
}
