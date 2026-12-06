// Package privatekey is the wireguard_private_key resource.
package privatekey

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/eyebrowkang/terraform-provider-wireguard/internal/resources/keepers"
	"github.com/eyebrowkang/terraform-provider-wireguard/internal/wgkey"
)

var (
	_ resource.ResourceWithImportState  = (*privateKey)(nil)
	_ resource.ResourceWithUpgradeState = (*privateKey)(nil)
)

// New returns the resource.
func New() resource.Resource {
	return &privateKey{}
}

type privateKey struct{}

type model struct {
	Keepers    types.Map    `tfsdk:"keepers"`
	PrivateKey types.String `tfsdk:"private_key"`
	PublicKey  types.String `tfsdk:"public_key"`
}

// newModel returns the model of the private key k.
func newModel(k wgkey.Key, keepers types.Map) model {
	return model{
		Keepers:    keepers,
		PrivateKey: types.StringValue(k.String()),
		PublicKey:  types.StringValue(k.PublicKey().String()),
	}
}

func (r *privateKey) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_private_key"
}

func (r *privateKey) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "A WireGuard private key and its public key, as `wg genkey` and `wg pubkey` make " +
			"them. The key is generated when the resource is created and kept in the state, which has to be " +
			"stored encrypted. Replacing the resource generates a new key: change `keepers`, use " +
			"`lifecycle.replace_triggered_by` or `terraform apply -replace`.",
		Version: 1,
		Attributes: map[string]schema.Attribute{
			"keepers": keepers.Attribute("private key"),
			"private_key": schema.StringAttribute{
				MarkdownDescription: "The private key, in Base64.",
				Computed:            true,
				Sensitive:           true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"public_key": schema.StringAttribute{
				MarkdownDescription: "The public key, in Base64.",
				Computed:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
		},
	}
}

func (r *privateKey) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan model
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, newModel(wgkey.NewPrivateKey(), plan.Keepers))...)
}

// Read keeps the state: the key exists nowhere else.
func (r *privateKey) Read(context.Context, resource.ReadRequest, *resource.ReadResponse) {}

// Update changes only the keepers: a change that rotates the key replaces the resource.
func (r *privateKey) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state model
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	state.Keepers = plan.Keepers
	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
}

// Delete removes the key from the state, which Terraform does after it returns.
func (r *privateKey) Delete(context.Context, resource.DeleteRequest, *resource.DeleteResponse) {}

// ImportState adopts an existing private key: the import ID is the key.
func (r *privateKey) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	k, err := wgkey.Parse(req.ID)
	if err != nil {
		resp.Diagnostics.AddError("Invalid import ID", "The import ID must be a WireGuard private key: "+err.Error()+".")
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, newModel(k, types.MapNull(types.StringType)))...)
}

func (r *privateKey) UpgradeState(context.Context) map[int64]resource.StateUpgrader {
	return map[int64]resource.StateUpgrader{
		0: keepers.UpgradeFromV0(map[string]schema.Attribute{
			"private_key": schema.StringAttribute{Computed: true, Sensitive: true},
			"public_key":  schema.StringAttribute{Computed: true},
		}),
	}
}
