package provider

import (
	"context"
	"encoding/json"
	"fmt"

	dtrack "github.com/DependencyTrack/client-go"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
)

var (
	_ datasource.DataSource              = &extensionConfigDataSource{}
	_ datasource.DataSourceWithConfigure = &extensionConfigDataSource{}
)

type (
	extensionConfigDataSource struct {
		client *dtrack.Client
		semver *Semver
	}

	extensionConfigDataSourceModel struct {
		ExtensionPoint types.String `tfsdk:"extension_point"`
		Extension      types.String `tfsdk:"extension"`
		Config         types.String `tfsdk:"config"`
	}
)

func NewExtensionConfigDataSource() datasource.DataSource {
	return &extensionConfigDataSource{}
}

func (*extensionConfigDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_extension_config"
}

func (*extensionConfigDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Reads an extension configuration. Requires API version >= 5.",
		Attributes: map[string]schema.Attribute{
			"extension_point": schema.StringAttribute{
				Description: "Name of the extension point.",
				Required:    true,
			},
			"extension": schema.StringAttribute{
				Description: "Name of the extension.",
				Required:    true,
			},
			"config": schema.StringAttribute{
				Description: "Configuration as a JSON object.",
				Computed:    true,
				Sensitive:   true,
			},
		},
	}
}

func (d *extensionConfigDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var state extensionConfigDataSourceModel
	diags := req.Config.Get(ctx, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	extensionPointName := state.ExtensionPoint.ValueString()
	extensionName := state.Extension.ValueString()

	if len(extensionPointName) == 0 {
		resp.Diagnostics.AddAttributeError(
			path.Root("extension_point"),
			"Unable to read extension config",
			"Empty extension_point was provided",
		)
	}
	if len(extensionName) == 0 {
		resp.Diagnostics.AddAttributeError(
			path.Root("extension"),
			"Unable to read extension config",
			"Empty extension was provided",
		)
	}
	if resp.Diagnostics.HasError() {
		return
	}
	identity := dtrack.ExtensionIdentity{ExtensionPointName: extensionPointName, ExtensionName: extensionName}

	tflog.Debug(ctx, "Reading Extension Configuration", map[string]any{
		"extension_point": identity.ExtensionPointName,
		"extension":       identity.ExtensionName,
	})
	config, err := d.client.Extension.GetConfig(ctx, identity)
	if err != nil {
		resp.Diagnostics.AddError(
			"Unable to read extension configuration",
			"Error for "+identity.ExtensionPointName+"/"+identity.ExtensionName+" from: "+err.Error(),
		)
		return
	}

	if config.Config == nil {
		resp.Diagnostics.AddError(
			"Unable to read extension config",
			"The API did not return a configuration object. Check extension "+identity.ExtensionPointName+"/"+identity.ExtensionName+" is configurable",
		)
		return
	}

	value, err := json.Marshal(config.Config)
	if err != nil {
		resp.Diagnostics.AddError("Unable to encode extension configuration", "Error from: "+err.Error())
		return
	}

	newState := extensionConfigDataSourceModel{
		Config:         types.StringValue(string(value)),
		ExtensionPoint: types.StringValue(identity.ExtensionPointName),
		Extension:      types.StringValue(identity.ExtensionName),
	}
	diags = resp.State.Set(ctx, &newState)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Debug(ctx, "Read Extension Configuration", map[string]any{
		"extension_point": identity.ExtensionPointName,
		"extension":       identity.ExtensionName,
	})
}

func (d *extensionConfigDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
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
