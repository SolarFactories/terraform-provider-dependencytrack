package provider

import (
	"context"
	"fmt"

	dtrack "github.com/DependencyTrack/client-go"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
)

var (
	_ datasource.DataSource              = &projectPropertiesDataSource{}
	_ datasource.DataSourceWithConfigure = &projectPropertiesDataSource{}
)

type (
	projectPropertiesDataSource struct {
		client *dtrack.Client
		semver *Semver
	}

	projectPropertiesDataSourceModel struct {
		Project    types.String             `tfsdk:"project"`
		Properties []projectPropertiesModel `tfsdk:"properties"`
	}
)

func NewProjectPropertiesDataSource() datasource.DataSource {
	return &projectPropertiesDataSource{}
}

func (*projectPropertiesDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_project_properties"
}

func (*projectPropertiesDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Fetch all Project properties on an existing project.",
		Attributes: map[string]schema.Attribute{
			"project": schema.StringAttribute{
				Description: "UUID of the project within DependencyTrack.",
				Required:    true,
			},
			"properties": schema.ListNestedAttribute{
				Description: "Existing properties within the Project.",
				Computed:    true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"group": schema.StringAttribute{
							Description: "Group Name for the project Property.",
							Computed:    true,
						},
						"name": schema.StringAttribute{
							Description: "Property Name for the project Property.",
							Computed:    true,
						},
						"value": schema.StringAttribute{
							Description: "Property Value for the project Property.",
							Computed:    true,
						},
						"type": schema.StringAttribute{
							Description: "Property Type for the project Property as a string enum.",
							Computed:    true,
						},
						"description": schema.StringAttribute{
							Description: "Description for the project Property.",
							Computed:    true,
						},
					},
				},
			},
		},
	}
}

func (d *projectPropertiesDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var state projectPropertiesDataSourceModel
	diags := req.Config.Get(ctx, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	tflog.Debug(ctx, "Reading Project Properties", map[string]any{
		"project": state.Project.ValueString(),
	})
	projectID, diag := TryParseUUID(state.Project, LifecycleRead, path.Root("project"))
	if diag != nil {
		resp.Diagnostics.Append(diag)
		return
	}
	properties, err := dtrack.FetchAll(func(po dtrack.PageOptions) (dtrack.Page[dtrack.ProjectProperty], error) {
		return d.client.ProjectProperty.GetAll(ctx, projectID, po)
	})
	if err != nil {
		resp.Diagnostics.AddError(
			"Unable to read Project Properties",
			"Error for project: "+projectID.String()+", from internal error: "+err.Error(),
		)
		return
	}
	newState := projectPropertiesDataSourceModel{
		Project: types.StringValue(projectID.String()),
		Properties: Map(properties, func(property dtrack.ProjectProperty) projectPropertiesModel {
			return projectPropertiesModel{
				Group:       types.StringValue(property.Group),
				Name:        types.StringValue(property.Name),
				Value:       types.StringValue(property.Value),
				Type:        types.StringValue(property.Type),
				Description: types.StringValue(property.Description),
			}
		}),
	}

	diags = resp.State.Set(ctx, &newState)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	tflog.Debug(ctx, "Read Project Properties", map[string]any{
		"project":      newState.Project.ValueString(),
		"properties.#": len(newState.Properties),
	})
}

func (d *projectPropertiesDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	clientInfoData, ok := req.ProviderData.(clientInfo)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Configure Type",
			fmt.Sprintf("Expected provider.clientInfo, got %T. Please report this issue to the provider developers.", req.ProviderData),
		)
		return
	}
	d.client = clientInfoData.client
	d.semver = clientInfoData.semver
}
