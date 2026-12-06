package keepers

import (
	"context"
	"maps"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

// UpgradeFromV0 upgrades the state of 0.1.0, schema version 0, which had a random id and a
// rotation string next to the keepers. The id goes, and the rotation moves into the keepers
// as keepers.rotation, overriding a keeper of that name. An empty map of keepers becomes
// none. keys are the resource's other attributes, its keys, which are copied as they are.
func UpgradeFromV0(keys map[string]schema.Attribute) resource.StateUpgrader {
	attributes := map[string]schema.Attribute{
		"id":       schema.StringAttribute{Computed: true},
		"keepers":  schema.MapAttribute{Optional: true, ElementType: types.StringType},
		"rotation": schema.StringAttribute{Optional: true},
	}
	maps.Copy(attributes, keys)

	return resource.StateUpgrader{
		PriorSchema: &schema.Schema{Attributes: attributes},
		StateUpgrader: func(ctx context.Context, req resource.UpgradeStateRequest, resp *resource.UpgradeStateResponse) {
			var keepers types.Map
			var rotation types.String
			resp.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root("keepers"), &keepers)...)
			resp.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root("rotation"), &rotation)...)
			if resp.Diagnostics.HasError() {
				return
			}
			// The state starts without a value; SetAttribute needs a typed one to fill in.
			resp.State.Raw = tftypes.NewValue(resp.State.Schema.Type().TerraformType(ctx), nil)

			merged := map[string]types.String{}
			if !keepers.IsNull() {
				resp.Diagnostics.Append(keepers.ElementsAs(ctx, &merged, false)...)
			}
			if !rotation.IsNull() {
				merged["rotation"] = rotation
			}
			if len(merged) == 0 {
				resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("keepers"), types.MapNull(types.StringType))...)
			} else {
				resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("keepers"), merged)...)
			}

			for name := range keys {
				var v types.String
				resp.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root(name), &v)...)
				resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root(name), v)...)
			}
		},
	}
}
