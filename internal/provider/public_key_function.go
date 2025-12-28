package provider

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/function"

	"github.com/eyebrowkang/terraform-provider-wireguard/internal/wgcrypto"
)

var _ function.Function = PublicKeyFunction{}

func NewPublicKeyFunction() function.Function {
	return PublicKeyFunction{}
}

type PublicKeyFunction struct{}

func (f PublicKeyFunction) Metadata(_ context.Context, req function.MetadataRequest, resp *function.MetadataResponse) {
	resp.Name = "public_key"
}

func (f PublicKeyFunction) Definition(_ context.Context, req function.DefinitionRequest, resp *function.DefinitionResponse) {
	resp.Definition = function.Definition{
		Summary:             "Derive a WireGuard public key from a private key",
		MarkdownDescription: "Given a WireGuard private key (base64), returns the corresponding public key (base64).",
		Parameters: []function.Parameter{
			function.StringParameter{
				Name:                "private_key",
				MarkdownDescription: "WireGuard private key, Base64-encoded.",
			},
		},
		Return: function.StringReturn{},
	}
}

func (f PublicKeyFunction) Run(ctx context.Context, req function.RunRequest, resp *function.RunResponse) {
	var privateKeyBase64 string

	resp.Error = function.ConcatFuncErrors(req.Arguments.Get(ctx, &privateKeyBase64))
	if resp.Error != nil {
		return
	}

	publicKeyBase64, err := wgcrypto.PublicKeyBase64(privateKeyBase64)
	if err != nil {
		resp.Error = function.NewArgumentFuncError(0, fmt.Sprintf("Invalid private_key: %s", err))
		return
	}

	resp.Error = function.ConcatFuncErrors(resp.Result.Set(ctx, publicKeyBase64))
}
