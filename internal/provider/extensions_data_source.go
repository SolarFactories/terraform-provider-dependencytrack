package provider

import (
	"context"
	"fmt"
	"slices"
	"strings"

	dtrack "github.com/DependencyTrack/client-go"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
)

var (
	_ datasource.DataSource              = &extensionsDataSource{}
	_ datasource.DataSourceWithConfigure = &extensionsDataSource{}
)

type (
	extensionsDataSource struct {
		client *dtrack.Client
		semver *Semver
	}

	extensionsModel struct {
		ExtensionPoint types.String     `tfsdk:"extension_point"`
		Extensions     []extensionModel `tfsdk:"extensions"`
	}

	extensionModel struct {
		Name         types.String `tfsdk:"name"`
		DisplayName  types.String `tfsdk:"display_name"`
		Configurable types.Bool   `tfsdk:"configurable"`
		Testable     types.Bool   `tfsdk:"testable"`
	}
)

func NewExtensionsDataSource() datasource.DataSource {
	return &extensionsDataSource{}
}

func (*extensionsDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_extensions"
}

func (*extensionsDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Lists extensions metdata for an extension point. Requires API version >= 5.",
		Attributes: map[string]schema.Attribute{
			"extension_point": schema.StringAttribute{
				Description: "Name of the extension point.",
				Required:    true,
			},
			"extensions": schema.ListNestedAttribute{
				Description: "Available extension metadata.",
				Computed:    true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"name": schema.StringAttribute{
							Description: "Name of the extension.",
							Computed:    true,
						},
						"display_name": schema.StringAttribute{
							Description: "Display name, if provided by the API. API 5.1+",
							Computed:    true,
						},
						"configurable": schema.BoolAttribute{
							Description: "Whether the extension is configurable.",
							Computed:    true,
						},
						"testable": schema.BoolAttribute{
							Description: "Whether the extension is testable.",
							Computed:    true,
						},
					}},
			},
		},
	}
}

func (d *extensionsDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var state extensionsModel
	diags := req.Config.Get(ctx, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	extensionPointName := state.ExtensionPoint.ValueString()

	err := validateExtensionIdentitySegment(extensionPointName)
	if err != nil {
		resp.Diagnostics.AddAttributeError(
			path.Root("extension_point"),
			"Unable to read list of extensions",
			"Invalid extension point: "+extensionPointName+", from inner error: "+err.Error(),
		)
		return
	}

	tflog.Debug(ctx, "Reading Extensions", map[string]any{
		"extension_point": extensionPointName,
	})
	extensions, err := d.client.Extension.GetAllExtensions(ctx, extensionPointName)
	if err != nil {
		resp.Diagnostics.AddError(
			"Unable to list extensions",
			"Error for extension point: "+extensionPointName+", from inner error: "+err.Error(),
		)
		return
	}

	slices.SortStableFunc(extensions.Items, func(a, b dtrack.Extension) int {
		return strings.Compare(a.Name, b.Name)
	})

	newState := state
	newState.Extensions = Map(extensions.Items, func(extension dtrack.Extension) extensionModel {
		return extensionModel{
			Name:         types.StringValue(extension.Name),
			DisplayName:  types.StringPointerValue(extension.DisplayName),
			Configurable: types.BoolValue(extension.Configurable),
			Testable:     types.BoolValue(extension.Testable),
		}
	})

	diags = resp.State.Set(ctx, &newState)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Debug(ctx, "Read Extensions", map[string]any{
		"extension_point": newState.ExtensionPoint.ValueString(),
		"extensions.#":    len(newState.Extensions),
	})
}

func (d *extensionsDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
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
