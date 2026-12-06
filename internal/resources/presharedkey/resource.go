// Package presharedkey is the wireguard_preshared_key resource.
package presharedkey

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
	_ resource.ResourceWithImportState  = (*presharedKey)(nil)
	_ resource.ResourceWithUpgradeState = (*presharedKey)(nil)
)

// New returns the resource.
func New() resource.Resource {
	return &presharedKey{}
}

type presharedKey struct{}

type model struct {
	Keepers      types.Map    `tfsdk:"keepers"`
	PresharedKey types.String `tfsdk:"preshared_key"`
}

func (r *presharedKey) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_preshared_key"
}

func (r *presharedKey) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "A WireGuard preshared key, as `wg genpsk` makes it. The key is generated when the " +
			"resource is created and kept in the state, which has to be stored encrypted. Replacing the resource " +
			"generates a new key: change `keepers`, use `lifecycle.replace_triggered_by` or " +
			"`terraform apply -replace`.",
		Version: 1,
		Attributes: map[string]schema.Attribute{
			"keepers": keepers.Attribute("preshared key"),
			"preshared_key": schema.StringAttribute{
				MarkdownDescription: "The preshared key, in Base64.",
				Computed:            true,
				Sensitive:           true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
		},
	}
}

func (r *presharedKey) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan model
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	plan.PresharedKey = types.StringValue(wgkey.NewPresharedKey().String())
	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
}

// Read keeps the state: the key exists nowhere else.
func (r *presharedKey) Read(context.Context, resource.ReadRequest, *resource.ReadResponse) {}

// Update changes only the keepers: a change that rotates the key replaces the resource.
func (r *presharedKey) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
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
func (r *presharedKey) Delete(context.Context, resource.DeleteRequest, *resource.DeleteResponse) {}

// ImportState adopts an existing preshared key: the import ID is the key.
func (r *presharedKey) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	k, err := wgkey.Parse(req.ID)
	if err != nil {
		resp.Diagnostics.AddError("Invalid import ID", "The import ID must be a WireGuard preshared key: "+err.Error()+".")
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, model{
		Keepers:      types.MapNull(types.StringType),
		PresharedKey: types.StringValue(k.String()),
	})...)
}

func (r *presharedKey) UpgradeState(context.Context) map[int64]resource.StateUpgrader {
	return map[int64]resource.StateUpgrader{
		0: keepers.UpgradeFromV0(map[string]schema.Attribute{
			"preshared_key": schema.StringAttribute{Computed: true, Sensitive: true},
		}),
	}
}
