// Copyright (c) HashiCorp, Inc.
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/function"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
)

// Ensure WireguardProvider satisfies various provider interfaces.
var _ provider.Provider = &WireguardProvider{}
var _ provider.ProviderWithFunctions = &WireguardProvider{}

// WireguardProvider defines the provider implementation.
type WireguardProvider struct {
	// version is set to the provider version on release, "dev" when the
	// provider is built and ran locally, and "test" when running acceptance
	// testing.
	version string
}

func (p *WireguardProvider) Metadata(ctx context.Context, req provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "wireguard"
	resp.Version = p.version
}

func (p *WireguardProvider) Schema(ctx context.Context, req provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Generate WireGuard keys (private/public/preshared) for use in Terraform configurations.",
	}
}

func (p *WireguardProvider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	// No provider-level configuration currently.
}

func (p *WireguardProvider) Resources(ctx context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		NewPrivateKeyResource,
		NewPresharedKeyResource,
	}
}

func (p *WireguardProvider) DataSources(ctx context.Context) []func() datasource.DataSource {
	return nil
}

func (p *WireguardProvider) Functions(ctx context.Context) []func() function.Function {
	return []func() function.Function{
		NewPublicKeyFunction,
	}
}

func New(version string) func() provider.Provider {
	return func() provider.Provider {
		return &WireguardProvider{
			version: version,
		}
	}
}
