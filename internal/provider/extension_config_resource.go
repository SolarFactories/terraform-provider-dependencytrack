package provider

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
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
	_ resource.Resource                = &extensionConfigResource{}
	_ resource.ResourceWithConfigure   = &extensionConfigResource{}
	_ resource.ResourceWithImportState = &extensionConfigResource{}
)

type (
	extensionConfigResource struct {
		client *dtrack.Client
		semver *Semver
	}

	extensionConfigModel struct {
		ID             types.String `tfsdk:"id"`
		ExtensionPoint types.String `tfsdk:"extension_point"`
		Extension      types.String `tfsdk:"extension"`
		Config         types.String `tfsdk:"config"`
	}
)

func NewExtensionConfigResource() resource.Resource {
	return &extensionConfigResource{}
}

func (*extensionConfigResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_extension_config"
}

func (*extensionConfigResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages an extension configuration. Requires API version >= 5. Removing this resource leaves the configuration unchanged.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description: "ID of the extension point. Has no meaning to DependencyTrack.",
				Computed:    true,
			},
			"extension_point": schema.StringAttribute{
				Description: "Name of the extension point.",
				Required:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"extension": schema.StringAttribute{
				Description: "Name of the extension.",
				Required:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"config": schema.StringAttribute{
				Description: "Extension Configuration. Must match the extension config schema as returned by DependencyTrack.",
				Required:    true,
				Sensitive:   true,
			},
		},
	}
}

func (r *extensionConfigResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan extensionConfigModel
	diags := req.Plan.Get(ctx, &plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	extensionPointName := plan.ExtensionPoint.ValueString()
	extensionName := plan.Extension.ValueString()

	tflog.Debug(ctx, "Creating Extension Configuration", map[string]any{
		"extension_point": extensionPointName,
		"extension":       extensionName,
	})
	err := r.uploadConfig(ctx, plan)
	if err != nil {
		resp.Diagnostics.AddError(
			"Within Create, unable to configure extension",
			"Within extension "+extensionPointName+"/"+extensionName+", from inner: "+err.Error(),
		)
		return
	}

	state := extensionConfigModel{
		ID:             types.StringValue(extensionPointName + "/" + extensionName),
		ExtensionPoint: types.StringValue(extensionPointName),
		Extension:      types.StringValue(extensionName),
		Config:         plan.Config,
	}

	diags = resp.State.Set(ctx, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Debug(ctx, "Created Extension Configuration", map[string]any{
		"extension_point": state.ExtensionPoint.ValueString(),
		"extension":       state.Extension.ValueString(),
	})
}

func (r *extensionConfigResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state extensionConfigModel
	diags := req.State.Get(ctx, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	extensionPointName := state.ExtensionPoint.ValueString()
	extensionName := state.Extension.ValueString()

	if len(extensionPointName) == 0 {
		resp.Diagnostics.AddAttributeError(
			path.Root("extension_point"),
			"Unable to read extension config resource",
			"Empty extension_point was provided",
		)
	}
	if len(extensionName) == 0 {
		resp.Diagnostics.AddAttributeError(
			path.Root("extension"),
			"Unable to read extension config resource",
			"Empty extension was provided",
		)
	}
	if resp.Diagnostics.HasError() {
		return
	}

	identity := dtrack.ExtensionIdentity{
		ExtensionPointName: extensionPointName,
		ExtensionName:      extensionName,
	}

	tflog.Debug(ctx, "Reading Extension Configuration resource", map[string]any{
		"extension_point": identity.ExtensionPointName,
		"extension":       identity.ExtensionName,
	})
	newConfig, err := r.fetchConfig(ctx, identity)
	if err != nil {
		var apiErr *dtrack.APIError
		if errors.As(err, &apiErr) && apiErr.StatusCode == http.StatusNotFound {
			tflog.Warn(ctx, "Unable to locate extension for config. Configuration will be removed from state.", map[string]any{
				"extension_point": identity.ExtensionPointName,
				"extension":       identity.ExtensionName,
			})
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError(
			"Unable to read extension configuration resource",
			"Within extension "+extensionPointName+"/"+extensionName+", from inner: "+err.Error(),
		)
		return
	}

	newState := state
	newState.Config = PreferConfiguredValue(state.Config, *newConfig)

	diags = resp.State.Set(ctx, &newState)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Debug(ctx, "Read Extension Configuration", map[string]any{
		"extension_point": newState.ExtensionPoint.ValueString(),
		"extension":       newState.Extension.ValueString(),
	})
}

func (r *extensionConfigResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan extensionConfigModel
	diags := req.Plan.Get(ctx, &plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	extensionPointName := plan.ExtensionPoint.ValueString()
	extensionName := plan.Extension.ValueString()

	tflog.Debug(ctx, "Updating Extension Configuration", map[string]any{
		"extension_point": extensionPointName,
		"extension":       extensionName,
	})
	err := r.uploadConfig(ctx, plan)
	if err != nil {
		resp.Diagnostics.AddError(
			"Unable to configure extension",
			"Within extension "+extensionPointName+"/"+extensionName+", from inner: "+err.Error(),
		)
		return
	}

	newState := extensionConfigModel{
		ID:             types.StringValue(extensionPointName + "/" + extensionName),
		Extension:      types.StringValue(extensionName),
		ExtensionPoint: types.StringValue(extensionPointName),
		Config:         plan.Config, // Return previous.
	}

	diags = resp.State.Set(ctx, &newState)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Debug(ctx, "Updated Extension Configuration", map[string]any{
		"extension_point": newState.ExtensionPoint.ValueString(),
		"extension":       newState.Extension.ValueString(),
	})
}

func (*extensionConfigResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	// API Configuration is retained, it just ceases to be managed by TF.
	var state extensionConfigModel
	diags := req.State.Get(ctx, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Debug(ctx, "Deleting Extension Configuration", map[string]any{
		"extension_point": state.ExtensionPoint.ValueString(),
		"extension":       state.Extension.ValueString(),
	})
}

func (r *extensionConfigResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	parts := strings.Split(req.ID, "/")
	if len(parts) != 2 {
		resp.Diagnostics.AddError("Invalid import ID", "Expected <extension_point>/<extension>.")
		return
	}

	identity, err := extensionIdentity(parts[0], parts[1])
	if err != nil {
		resp.Diagnostics.AddError(
			"Invalid import ID",
			err.Error(),
		)
		return
	}

	extensionConfig, err := r.fetchConfig(ctx, *identity)
	if err != nil {
		resp.Diagnostics.AddError(
			"Unable to import extension configuration",
			"Within extension "+identity.ExtensionPointName+"/"+identity.ExtensionName+", from inner: "+err.Error(),
		)
		return
	}

	state := extensionConfigModel{
		ID:             types.StringValue(identity.ExtensionPointName + "/" + identity.ExtensionName),
		ExtensionPoint: types.StringValue(identity.ExtensionPointName),
		Extension:      types.StringValue(identity.ExtensionName),
		Config:         types.StringValue(*extensionConfig),
	}
	diags := resp.State.Set(ctx, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Debug(ctx, "Imported Extension Configuration", map[string]any{
		"extension_point": state.ExtensionPoint.ValueString(),
		"extension":       state.Extension.ValueString(),
	})
}

func (r *extensionConfigResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	clientInfoData, ok := req.ProviderData.(clientInfo)
	if !ok {
		resp.Diagnostics.AddError("Unexpected Configure Type",
			fmt.Sprintf("Expected provider.clientInfo, got %T. Please report this issue to the provider developers.", req.ProviderData))
		return
	}

	r.client = clientInfoData.client
	r.semver = clientInfoData.semver
}

func (r *extensionConfigResource) fetchConfig(ctx context.Context, identity dtrack.ExtensionIdentity) (*string, error) {
	config, err := r.client.Extension.GetConfig(ctx, identity)
	if err != nil {
		return nil, fmt.Errorf("read extension configuration: %w", err)
	}

	if config.Config == nil {
		return nil, errors.New("the API did not return a configuration object")
	}

	value, err := json.Marshal(config.Config)
	if err != nil {
		return nil, fmt.Errorf("encode extension configuration: %w", err)
	}

	valueS := string(value)

	return &valueS, nil
}

func (r *extensionConfigResource) uploadConfig(ctx context.Context, plan extensionConfigModel) error {
	identity, err := extensionIdentity(plan.ExtensionPoint.ValueString(), plan.Extension.ValueString())
	if err != nil {
		return err
	}

	config, err := parseExtensionConfig(plan.Config.ValueString())
	if err != nil {
		return fmt.Errorf("invalid configuration: %w", err)
	}

	err = r.client.Extension.UpdateConfig(ctx, *identity, config)
	var apiErr *dtrack.APIError
	if errors.As(err, &apiErr) && apiErr.StatusCode == http.StatusNotModified {
		return nil
	}

	if err != nil {
		return fmt.Errorf("update extension configuration: %w", err)
	}

	return nil
}

func extensionIdentity(point, extension string) (*dtrack.ExtensionIdentity, error) {
	err := validateExtensionIdentitySegment(point)
	if err != nil {
		return nil, fmt.Errorf("invalid extension point: %w", err)
	}

	err = validateExtensionIdentitySegment(extension)
	if err != nil {
		return nil, fmt.Errorf("invalid extension: %w", err)
	}

	return &dtrack.ExtensionIdentity{ExtensionPointName: point, ExtensionName: extension}, nil
}

func validateExtensionIdentitySegment(name string) error {
	if name == "" || strings.ContainsAny(name, "/?#%") || name == "." || name == ".." {
		return errors.New("extension identity segment must be a nonempty path segment without '/', '?', '#', or '%'")
	}

	return nil
}

func parseExtensionConfig(value string) (dtrack.ExtensionConfig, error) {
	var config map[string]any
	decoder := json.NewDecoder(strings.NewReader(value))
	decoder.UseNumber()
	err := decoder.Decode(&config)
	if err != nil {
		return dtrack.ExtensionConfig{}, fmt.Errorf("decode JSON: %w", err)
	}

	if !json.Valid([]byte(value)) {
		return dtrack.ExtensionConfig{}, errors.New("configuration must be a single JSON object")
	}

	if config == nil {
		return dtrack.ExtensionConfig{}, errors.New("configuration must be a JSON object")
	}

	return dtrack.ExtensionConfig{Config: config}, nil
}
