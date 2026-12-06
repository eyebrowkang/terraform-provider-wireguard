// Package keepers is the keepers attribute that both resources share: changing it from one
// map to another replaces the resource, and so generates a new key.
package keepers

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework-validators/mapvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/mapplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const description = "Only a change from one map to another replaces the key. Setting keepers where there were " +
	"none, or removing them, is an update in place, so that keepers can be added to an imported key " +
	"without rotating it."

// Attribute returns the keepers attribute. key is the name of the key that it rotates, such as
// "private key".
func Attribute(key string) schema.MapAttribute {
	return schema.MapAttribute{
		MarkdownDescription: "Arbitrary strings, such as `{ rotation = \"2026-12\" }`: changing them generates a new " +
			key + ". " + description + " It can't be empty; leave it unset for none.",
		Optional:    true,
		ElementType: types.StringType,
		Validators:  []validator.Map{mapvalidator.SizeAtLeast(1)},
		PlanModifiers: []planmodifier.Map{
			mapplanmodifier.RequiresReplaceIf(replaceIf, description, description),
		},
	}
}

// replaceIf replaces the resource when the keepers change from one map to another. The plan
// modifier only calls it when the resource exists and the keepers change, which includes an
// unknown map or unknown values.
func replaceIf(_ context.Context, req planmodifier.MapRequest, resp *mapplanmodifier.RequiresReplaceIfFuncResponse) {
	resp.RequiresReplace = !req.StateValue.IsNull() && !req.PlanValue.IsNull()
}
