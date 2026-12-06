// Package acctest holds what the acceptance tests share. They run Terraform, and only when
// TF_ACC is set: make testacc sets it.
package acctest

import (
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"

	"github.com/eyebrowkang/terraform-provider-wireguard/internal/provider"
)

// ProviderFactories serve the provider to Terraform.
var ProviderFactories = map[string]func() (tfprotov6.ProviderServer, error){
	"wireguard": providerserver.NewProtocol6WithError(provider.New("test")()),
}

// V010 is the provider's first release, from the Registry, for the tests of the upgrade.
var V010 = map[string]resource.ExternalProvider{
	"wireguard": {Source: "eyebrowkang/wireguard", VersionConstraint: "0.1.0"},
}

// KeyRegexp matches a key in Base64.
var KeyRegexp = regexp.MustCompile(`^[A-Za-z0-9+/]{43}=$`)

// ErrorRegexp matches the message msg in Terraform's output, which wraps lines: each space in
// msg matches any whitespace.
func ErrorRegexp(msg string) *regexp.Regexp {
	return regexp.MustCompile(strings.Join(strings.Fields(regexp.QuoteMeta(msg)), `\s+`))
}

// Example returns a file under examples/, such as "resources/wireguard_private_key/resource.tf".
// The examples in the documentation run in the tests.
func Example(t *testing.T, name string) string {
	t.Helper()
	_, file, _, _ := runtime.Caller(0)
	b, err := os.ReadFile(filepath.Join(filepath.Dir(file), "..", "..", "examples", name))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}
