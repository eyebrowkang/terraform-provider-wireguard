// Package publickey is the public_key function.
package publickey

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/function"

	"github.com/eyebrowkang/terraform-provider-wireguard/internal/wgkey"
)

var _ function.Function = publicKey{}

// New returns the function.
func New() function.Function {
	return publicKey{}
}

type publicKey struct{}

func (publicKey) Metadata(_ context.Context, _ function.MetadataRequest, resp *function.MetadataResponse) {
	resp.Name = "public_key"
}

func (publicKey) Definition(_ context.Context, _ function.DefinitionRequest, resp *function.DefinitionResponse) {
	resp.Definition = function.Definition{
		Summary: "The public key of a WireGuard private key",
		MarkdownDescription: "Returns the public key of a WireGuard private key in Base64, as `wg pubkey` does. " +
			"Trailing line breaks are ignored, so `file(\"server.key\")` works. A private key that isn't " +
			"clamped is accepted, as `wg` accepts it.",
		Parameters: []function.Parameter{
			function.StringParameter{
				Name:                "private_key",
				MarkdownDescription: "The private key, in Base64.",
			},
		},
		Return: function.StringReturn{},
	}
}

func (publicKey) Run(ctx context.Context, req function.RunRequest, resp *function.RunResponse) {
	var s string
	resp.Error = req.Arguments.Get(ctx, &s)
	if resp.Error != nil {
		return
	}
	k, err := wgkey.Parse(s)
	if err != nil {
		resp.Error = function.NewArgumentFuncError(0, "Invalid private key: "+err.Error())
		return
	}
	resp.Error = resp.Result.Set(ctx, k.PublicKey().String())
}
