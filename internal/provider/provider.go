// Package provider is the Terraform provider for WireGuard keys.
package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/function"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"

	"github.com/eyebrowkang/terraform-provider-wireguard/internal/functions/publickey"
	"github.com/eyebrowkang/terraform-provider-wireguard/internal/resources/presharedkey"
	"github.com/eyebrowkang/terraform-provider-wireguard/internal/resources/privatekey"
)

var _ provider.ProviderWithFunctions = (*wireguardProvider)(nil)

type wireguardProvider struct {
	version string
}

// New returns a function that creates the provider, as providerserver expects.
func New(version string) func() provider.Provider {
	return func() provider.Provider {
		return &wireguardProvider{version: version}
	}
}

func (p *wireguardProvider) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "wireguard"
	resp.Version = p.version
}

func (p *wireguardProvider) Schema(_ context.Context, _ provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Generates WireGuard keys, the same as `wg genkey`, `wg pubkey` and `wg genpsk` make.",
	}
}

// Configure does nothing: the provider has no settings.
func (p *wireguardProvider) Configure(context.Context, provider.ConfigureRequest, *provider.ConfigureResponse) {
}

func (p *wireguardProvider) Resources(context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		privatekey.New,
		presharedkey.New,
	}
}

func (p *wireguardProvider) DataSources(context.Context) []func() datasource.DataSource {
	return nil
}

func (p *wireguardProvider) Functions(context.Context) []func() function.Function {
	return []func() function.Function{
		publickey.New,
	}
}
