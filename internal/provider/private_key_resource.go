package provider

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/mapplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"

	"github.com/eyebrowkang/terraform-provider-wireguard/internal/wgcrypto"
)

var _ resource.Resource = &PrivateKeyResource{}

func NewPrivateKeyResource() resource.Resource {
	return &PrivateKeyResource{}
}

type PrivateKeyResource struct{}

type PrivateKeyResourceModel struct {
	ID         types.String `tfsdk:"id"`
	Keepers    types.Map    `tfsdk:"keepers"`
	Rotation   types.String `tfsdk:"rotation"`
	PrivateKey types.String `tfsdk:"private_key"`
	PublicKey  types.String `tfsdk:"public_key"`
}

func (r *PrivateKeyResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_private_key"
}

func (r *PrivateKeyResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Generates a WireGuard private/public key pair.",

		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Unique identifier for this keypair in Terraform state.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"keepers": schema.MapAttribute{
				Optional:            true,
				ElementType:         types.StringType,
				MarkdownDescription: "Arbitrary map of values that, when changed, will force replacement (key regeneration).",
				PlanModifiers: []planmodifier.Map{
					mapplanmodifier.RequiresReplace(),
				},
			},
			"rotation": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Arbitrary string that, when changed, will force replacement (key rotation).",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"private_key": schema.StringAttribute{
				Computed:            true,
				Sensitive:           true,
				MarkdownDescription: "WireGuard private key, Base64-encoded.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"public_key": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "WireGuard public key, Base64-encoded.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
		},
	}
}

func (r *PrivateKeyResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data PrivateKeyResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	resourceID, err := newResourceID()
	if err != nil {
		resp.Diagnostics.AddError("ID Generation Error", fmt.Sprintf("Unable to generate resource ID: %s", err))
		return
	}

	privateKey, publicKey, err := wgcrypto.GenerateKeyPairBase64()
	if err != nil {
		resp.Diagnostics.AddError("Key Generation Error", fmt.Sprintf("Unable to generate WireGuard keypair: %s", err))
		return
	}

	data.ID = types.StringValue(resourceID)
	data.PrivateKey = types.StringValue(privateKey)
	data.PublicKey = types.StringValue(publicKey)

	tflog.Trace(ctx, "generated wireguard keypair", map[string]any{
		"resource_type": "wireguard_private_key",
	})

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *PrivateKeyResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data PrivateKeyResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *PrivateKeyResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan PrivateKeyResourceModel
	var state PrivateKeyResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	plan.ID = state.ID
	plan.PrivateKey = state.PrivateKey
	plan.PublicKey = state.PublicKey

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *PrivateKeyResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	// Nothing to do.
}
