package provider

import (
	"context"
	"fmt"
	"slices"
	"strings"

	dtrack "github.com/DependencyTrack/client-go"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
)

var (
	_ datasource.DataSource              = &extensionPointsDataSource{}
	_ datasource.DataSourceWithConfigure = &extensionPointsDataSource{}
)

type (
	extensionPointsDataSource struct {
		client *dtrack.Client
		semver *Semver
	}

	extensionPointsModel struct {
		ExtensionPoints []extensionPointModel `tfsdk:"extension_points"`
	}

	extensionPointModel struct {
		Name types.String `tfsdk:"name"`
	}
)

func NewExtensionPointsDataSource() datasource.DataSource {
	return &extensionPointsDataSource{}
}

func (*extensionPointsDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_extension_points"
}

func (*extensionPointsDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Lists extension points. Requires API version >= 5.",
		Attributes: map[string]schema.Attribute{
			"extension_points": schema.ListNestedAttribute{
				Description: "Available extension points.",
				Computed:    true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"name": schema.StringAttribute{
							Description: "Name of the extension point.",
							Computed:    true,
						},
					}},
			},
		},
	}
}

func (d *extensionPointsDataSource) Read(ctx context.Context, _ datasource.ReadRequest, resp *datasource.ReadResponse) {
	tflog.Debug(ctx, "Reading Extension Points")
	extensionPoints, err := d.client.Extension.GetAllExtensionPoints(ctx)
	if err != nil {
		resp.Diagnostics.AddError(
			"Unable to list extension points",
			"Error from: "+err.Error(),
		)
		return
	}

	slices.SortStableFunc(extensionPoints.Items, func(a, b dtrack.ExtensionPoint) int {
		return strings.Compare(a.Name, b.Name)
	})
	state := extensionPointsModel{
		ExtensionPoints: Map(extensionPoints.Items, func(point dtrack.ExtensionPoint) extensionPointModel {
			return extensionPointModel{
				Name: types.StringValue(point.Name),
			}
		}),
	}

	diags := resp.State.Set(ctx, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Debug(ctx, "Read Extension Points", map[string]any{
		"extension_points.#": len(state.ExtensionPoints),
	})
}

func (d *extensionPointsDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	clientInfoData, ok := req.ProviderData.(clientInfo)
	if !ok {
		resp.Diagnostics.AddError("Unexpected Configure Type",
			fmt.Sprintf("Expected provider.clientInfo, got %T. Please report this issue to the provider developers.", req.ProviderData))
		return
	}

	d.client = clientInfoData.client
	d.semver = clientInfoData.semver
}
