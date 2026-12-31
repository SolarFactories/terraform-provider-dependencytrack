package provider

import (
	"context"
	"fmt"
	"slices"
	"strings"

	dtrack "github.com/DependencyTrack/client-go"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
)

var (
	_ resource.Resource                = &configPropertyResource{}
	_ resource.ResourceWithConfigure   = &configPropertyResource{}
	_ resource.ResourceWithImportState = &configPropertyResource{}
)

type (
	configPropertyResource struct {
		client *dtrack.Client
		semver *Semver
	}

	configPropertyResourceModel struct {
		ID          types.String `tfsdk:"id"`
		Group       types.String `tfsdk:"group"`
		Name        types.String `tfsdk:"name"`
		Value       types.String `tfsdk:"value"`
		Type        types.String `tfsdk:"type"`
		Description types.String `tfsdk:"description"`
	}
)

func NewConfigPropertyResource() resource.Resource {
	return &configPropertyResource{}
}

func (*configPropertyResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_config_property"
}

func (*configPropertyResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages a Config Property.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description: "ID used by provider. Has no meaning to DependencyTrack.",
				Computed:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"group": schema.StringAttribute{
				Description: "Group name of the Config Property.",
				Required:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"name": schema.StringAttribute{
				Description: "Property name of the Config Property.",
				Required:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"value": schema.StringAttribute{
				Description: "Value of the Config Property.",
				Required:    true,
			},
			"type": schema.StringAttribute{
				Description: "Type of the Config Property. See DependencyTrack for valid enum values.",
				Required:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"description": schema.StringAttribute{
				Description: "Description of the Config Property.",
				Computed:    true,
			},
		},
	}
}

func (r *configPropertyResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan configPropertyResourceModel
	diags := req.Plan.Get(ctx, &plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	propertyReq := dtrack.ConfigProperty{
		GroupName: plan.Group.ValueString(),
		Name:      plan.Name.ValueString(),
		Value:     plan.Value.ValueString(),
		Type:      plan.Type.ValueString(),
	}

	tflog.Debug(ctx, "Configuring a config property", map[string]any{
		"group": propertyReq.GroupName,
		"name":  propertyReq.Name,
		"value": propertyReq.Value,
		"type":  propertyReq.Type,
	})
	propertyRes, err := r.client.Config.Update(ctx, propertyReq)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error configuring config property.",
			"Unexpected error: "+err.Error(),
		)
		return
	}
	propertyState := configPropertyResourceModel{
		ID:          types.StringValue(fmt.Sprintf("%s/%s", propertyRes.GroupName, propertyRes.Name)),
		Group:       types.StringValue(propertyRes.GroupName),
		Name:        types.StringValue(propertyRes.Name),
		Value:       types.StringValue(propertyRes.Value),
		Type:        types.StringValue(propertyRes.Type),
		Description: types.StringValue(propertyRes.Description),
	}
	if propertyRes.Type == PropertyTypeEncryptedString {
		propertyState.Value = plan.Value
	}
	if propertyRes.GroupName == "vuln-source" && propertyRes.Name == "google.osv.enabled" {
		requestedSorted := slices.SortedStableFunc(strings.SplitSeq(propertyReq.Value, ";"), strings.Compare)
		responseSorted := slices.SortedStableFunc(strings.SplitSeq(propertyRes.Value, ";"), strings.Compare)
		if slices.EqualFunc(requestedSorted, responseSorted, strings.EqualFold) {
			propertyState.Value = types.StringValue(propertyReq.Value)
		}
	}

	diags = resp.State.Set(ctx, &propertyState)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	tflog.Debug(ctx, "Created a config property", map[string]any{
		"id":          propertyState.ID.ValueString(),
		"group":       propertyState.Group.ValueString(),
		"name":        propertyState.Name.ValueString(),
		"value":       propertyState.Value.ValueString(),
		"type":        propertyState.Type.ValueString(),
		"description": propertyState.Description.ValueString(),
	})
}

func (r *configPropertyResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state configPropertyResourceModel
	diags := req.State.Get(ctx, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	groupName := state.Group.ValueString()
	propertyName := state.Name.ValueString()

	tflog.Debug(ctx, "Reading config property", map[string]any{
		"group": groupName,
		"name":  propertyName,
	})
	configProperty, err := r.client.Config.Get(ctx, groupName, propertyName)
	if err != nil {
		err := err.Error()
		// TODO: Not covered by test. Same as todo within `Delete`.
		if err == "The config property could not be found. (status: 404)" {
			tflog.Warn(ctx, "Missing Config Property when reading. Will be removed from state.", map[string]any{
				"group": state.Group.ValueString(),
				"name":  state.Name.ValueString(),
				"type":  state.Type.ValueString(),
				"value": state.Value.ValueString(),
			})
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddAttributeError(
			path.Root("config"),
			"Within Read, unable to fetch config property.",
			"Error from: "+err,
		)
		return
	}
	propertyState := configPropertyResourceModel{
		ID:          types.StringValue(fmt.Sprintf("%s/%s", configProperty.GroupName, configProperty.Name)),
		Group:       types.StringValue(configProperty.GroupName),
		Name:        types.StringValue(configProperty.Name),
		Value:       types.StringValue(configProperty.Value),
		Type:        types.StringValue(configProperty.Type),
		Description: types.StringValue(configProperty.Description),
	}
	if configProperty.Type == PropertyTypeEncryptedString {
		propertyState.Value = state.Value
	}
	if configProperty.GroupName == "vuln-source" && configProperty.Name == "google.osv.enabled" && !state.Value.IsUnknown() {
		currentSorted := slices.SortedStableFunc(strings.SplitSeq(state.Value.ValueString(), ";"), strings.Compare)
		responseSorted := slices.SortedStableFunc(strings.SplitSeq(configProperty.Value, ";"), strings.Compare)
		if slices.EqualFunc(currentSorted, responseSorted, strings.EqualFold) {
			propertyState.Value = state.Value
		}
	}

	diags = resp.State.Set(ctx, &propertyState)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	tflog.Debug(ctx, "Read config property", map[string]any{
		"id":          propertyState.ID.ValueString(),
		"group":       propertyState.Group.ValueString(),
		"name":        propertyState.Name.ValueString(),
		"value":       propertyState.Value.ValueString(),
		"type":        propertyState.Type.ValueString(),
		"description": propertyState.Description.ValueString(),
	})
}

func (r *configPropertyResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan configPropertyResourceModel
	diags := req.Plan.Get(ctx, &plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	propertyReq := dtrack.ConfigProperty{
		GroupName: plan.Group.ValueString(),
		Name:      plan.Name.ValueString(),
		Value:     plan.Value.ValueString(),
		Type:      plan.Type.ValueString(),
	}

	tflog.Debug(ctx, "Updating config property", map[string]any{
		"group": propertyReq.GroupName,
		"name":  propertyReq.Name,
		"value": propertyReq.Value,
		"type":  propertyReq.Type,
	})

	propertyRes, err := r.client.Config.Update(ctx, propertyReq)
	if err != nil {
		resp.Diagnostics.AddError(
			"Unable to update config property.",
			"Error from: "+err.Error(),
		)
		return
	}
	state := configPropertyResourceModel{
		ID:          types.StringValue(fmt.Sprintf("%s/%s", propertyRes.GroupName, propertyRes.Name)),
		Group:       types.StringValue(propertyRes.GroupName),
		Name:        types.StringValue(propertyRes.Name),
		Value:       types.StringValue(propertyRes.Value),
		Type:        types.StringValue(propertyRes.Type),
		Description: types.StringValue(propertyRes.Description),
	}
	if propertyRes.Type == PropertyTypeEncryptedString {
		state.Value = plan.Value
	}
	if propertyRes.GroupName == "vuln-source" && propertyRes.Name == "google.osv.enabled" {
		requestedSorted := slices.SortedStableFunc(strings.SplitSeq(propertyReq.Value, ";"), strings.Compare)
		responseSorted := slices.SortedStableFunc(strings.SplitSeq(propertyRes.Value, ";"), strings.Compare)
		if slices.EqualFunc(requestedSorted, responseSorted, strings.EqualFold) {
			state.Value = types.StringValue(propertyReq.Value)
		}
	}

	diags = resp.State.Set(ctx, state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	tflog.Debug(ctx, "Updated config property", map[string]any{
		"id":          state.ID.ValueString(),
		"group":       state.Group.ValueString(),
		"name":        state.Name.ValueString(),
		"value":       state.Value.ValueString(),
		"type":        state.Type.ValueString(),
		"description": state.Description.ValueString(),
	})
}

func (r *configPropertyResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state configPropertyResourceModel
	diags := req.State.Get(ctx, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	propertyReq := dtrack.ConfigProperty{
		GroupName: state.Group.ValueString(),
		Name:      state.Name.ValueString(),
		Type:      state.Type.ValueString(),
		Value:     "",
	}
	tflog.Debug(ctx, "Deleting config property", map[string]any{
		"group": propertyReq.GroupName,
		"name":  propertyReq.Name,
		"type":  propertyReq.Type,
	})

	if !ConfigPropertyAcceptsEmptyValue(propertyReq.GroupName, propertyReq.Name, propertyReq.Type) {
		resp.Diagnostics.AddWarning(
			"Unable to delete config property",
			fmt.Sprintf("Config property: %s / %s does not accept an empty value, so has retained it's current value.", propertyReq.GroupName, propertyReq.Name),
		)
		tflog.Warn(ctx, "Unable to delete config property, since does not permit an empty value. It has retained it's current value.", map[string]any{
			"group": state.Group.ValueString(),
			"name":  state.Name.ValueString(),
			"type":  state.Type.ValueString(),
		})
		return
	}

	_, err := r.client.Config.Update(ctx, propertyReq)
	if err != nil {
		err := err.Error()
		// TODO: Not covered by test.
		if err == "The config property could not be found. (status: 404)" {
			tflog.Warn(ctx, "Unable to delete missing config property. Will be removed from state", map[string]any{
				"group": state.Group.ValueString(),
				"name":  state.Name.ValueString(),
				"type":  state.Type.ValueString(),
				"value": state.Value.ValueString(),
			})
			return
		}
		resp.Diagnostics.AddError(
			"Unable to delete config property.",
			"Error from: "+err,
		)
		return
	}
	tflog.Debug(ctx, "Deleted config property", map[string]any{
		"id":    state.ID.ValueString(),
		"group": state.Group.ValueString(),
		"name":  state.Name.ValueString(),
		"value": state.Value.ValueString(),
		"type":  state.Type.ValueString(),
	})
}

func (r *configPropertyResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	idParts := strings.Split(req.ID, "/")
	if len(idParts) != 2 || idParts[0] == "" || idParts[1] == "" {
		resp.Diagnostics.AddError(
			"Unexpected import id",
			"Expected id in format <Group>/<Name>. Received "+req.ID,
		)
		return
	}
	groupName := idParts[0]
	propertyName := idParts[1]
	tflog.Debug(ctx, "Importing Config Property", map[string]any{
		"group": groupName,
		"name":  propertyName,
	})

	property, err := r.client.Config.Get(ctx, groupName, propertyName)
	if err != nil {
		resp.Diagnostics.AddError(
			"Within Import, unable to locate config property.",
			"Unexpected error from: "+err.Error(),
		)
		return
	}
	propertyState := configPropertyResourceModel{
		ID:    types.StringValue(fmt.Sprintf("%s/%s", property.GroupName, property.Name)),
		Group: types.StringValue(property.GroupName),
		Name:  types.StringValue(property.Name),
		// If Type == "ENCRYPTEDSTRING", then Value will be placeholder text.
		Value:       types.StringValue(property.Value),
		Type:        types.StringValue(property.Type),
		Description: types.StringValue(property.Description),
	}
	diags := resp.State.Set(ctx, propertyState)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	tflog.Debug(ctx, "Imported config property", map[string]any{
		"id":          propertyState.ID.ValueString(),
		"group":       propertyState.Group.ValueString(),
		"name":        propertyState.Name.ValueString(),
		"value":       propertyState.Value.ValueString(),
		"type":        propertyState.Type.ValueString(),
		"description": propertyState.Description.ValueString(),
	})
}

func (r *configPropertyResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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
	r.client = clientInfoData.client
	r.semver = clientInfoData.semver
}
