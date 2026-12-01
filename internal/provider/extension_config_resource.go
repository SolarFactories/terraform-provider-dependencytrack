package provider

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"

	dtrack "github.com/DependencyTrack/client-go"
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
	}

	extensionConfigModel struct {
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
			"extension_point": schema.StringAttribute{
				Description:   "Name of the extension point.",
				Required:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"extension": schema.StringAttribute{
				Description:   "Name of the extension.",
				Required:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"config": schema.StringAttribute{
				Description: "JSON object containing the complete configuration. Secret reference fields must contain managed secret names, not credentials.",
				Required:    true,
				Sensitive:   true,
			},
		},
	}
}

func extensionIdentity(point, extension string) (dtrack.ExtensionIdentity, error) {
	err := validateExtensionName(point)
	if err != nil {
		return dtrack.ExtensionIdentity{}, fmt.Errorf("invalid extension point: %w", err)
	}

	err = validateExtensionName(extension)
	if err != nil {
		return dtrack.ExtensionIdentity{}, fmt.Errorf("invalid extension: %w", err)
	}

	return dtrack.ExtensionIdentity{ExtensionPointName: point, ExtensionName: extension}, nil
}

func validateExtensionName(name string) error {
	if name == "" || strings.ContainsAny(name, "/?#%") || name == "." || name == ".." {
		return errors.New("name must be a nonempty path segment without '/', '?', '#', or '%'")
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

func (r *extensionConfigResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan extensionConfigModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Debug(ctx, "Creating Extension Configuration", map[string]any{
		"extension_point": plan.ExtensionPoint.ValueString(), "extension": plan.Extension.ValueString(),
	})
	err := r.write(ctx, plan)
	if err != nil {
		resp.Diagnostics.AddError("Unable to configure extension", err.Error())
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Debug(ctx, "Created Extension Configuration", map[string]any{
		"extension_point": plan.ExtensionPoint.ValueString(), "extension": plan.Extension.ValueString(),
	})
}

func (r *extensionConfigResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state extensionConfigModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	identity, err := extensionIdentity(state.ExtensionPoint.ValueString(), state.Extension.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Invalid extension identity", err.Error())
		return
	}

	tflog.Debug(ctx, "Reading Extension Configuration", map[string]any{
		"extension_point": identity.ExtensionPointName, "extension": identity.ExtensionName,
	})
	value, err := r.readConfig(ctx, identity)
	if err != nil {
		var apiErr *dtrack.APIError
		if errors.As(err, &apiErr) && apiErr.StatusCode == http.StatusNotFound {
			tflog.Warn(ctx, "Missing Extension Configuration. Will be removed from state.", map[string]any{
				"extension_point": identity.ExtensionPointName, "extension": identity.ExtensionName,
			})
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Unable to read extension configuration", err.Error())
		return
	}

	state.Config = PreferConfiguredValue(state.Config, value)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Debug(ctx, "Read Extension Configuration", map[string]any{
		"extension_point": identity.ExtensionPointName, "extension": identity.ExtensionName,
	})
}

func (r *extensionConfigResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan extensionConfigModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Debug(ctx, "Updating Extension Configuration", map[string]any{
		"extension_point": plan.ExtensionPoint.ValueString(), "extension": plan.Extension.ValueString(),
	})
	err := r.write(ctx, plan)
	if err != nil {
		resp.Diagnostics.AddError("Unable to configure extension", err.Error())
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Debug(ctx, "Updated Extension Configuration", map[string]any{
		"extension_point": plan.ExtensionPoint.ValueString(), "extension": plan.Extension.ValueString(),
	})
}

func (*extensionConfigResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state extensionConfigModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Debug(ctx, "Removing Extension Configuration from state without changing the API", map[string]any{
		"extension_point": state.ExtensionPoint.ValueString(), "extension": state.Extension.ValueString(),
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
		resp.Diagnostics.AddError("Invalid import ID", err.Error())
		return
	}

	value, err := r.readConfig(ctx, identity)
	if err != nil {
		resp.Diagnostics.AddError("Unable to import extension configuration", "Error from: "+err.Error())
		return
	}

	state := extensionConfigModel{
		ExtensionPoint: types.StringValue(identity.ExtensionPointName),
		Extension:      types.StringValue(identity.ExtensionName),
		Config:         types.StringValue(value),
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Debug(ctx, "Imported Extension Configuration", map[string]any{
		"extension_point": identity.ExtensionPointName, "extension": identity.ExtensionName,
	})
}

func (r *extensionConfigResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	info, ok := req.ProviderData.(clientInfo)
	if !ok {
		resp.Diagnostics.AddError("Unexpected Configure Type",
			fmt.Sprintf("Expected provider.clientInfo, got %T. Please report this issue to the provider developers.", req.ProviderData))
		return
	}

	r.client = info.client
}

func (r *extensionConfigResource) readConfig(ctx context.Context, identity dtrack.ExtensionIdentity) (string, error) {
	config, err := r.client.Extension.GetExtensionConfig(ctx, identity)
	if err != nil {
		return "", fmt.Errorf("read extension configuration: %w", err)
	}

	if config.Config == nil {
		return "", errors.New("the API did not return a configuration object")
	}

	value, err := json.Marshal(config.Config)
	if err != nil {
		return "", fmt.Errorf("encode extension configuration: %w", err)
	}

	return string(value), nil
}

func (r *extensionConfigResource) write(ctx context.Context, plan extensionConfigModel) error {
	identity, err := extensionIdentity(plan.ExtensionPoint.ValueString(), plan.Extension.ValueString())
	if err != nil {
		return err
	}

	config, err := parseExtensionConfig(plan.Config.ValueString())
	if err != nil {
		return fmt.Errorf("invalid configuration: %w", err)
	}

	err = r.client.Extension.UpdateExtensionConfig(ctx, identity, config)
	var apiErr *dtrack.APIError
	if errors.As(err, &apiErr) && apiErr.StatusCode == http.StatusNotModified {
		return nil
	}

	if err != nil {
		return fmt.Errorf("update extension configuration: %w", err)
	}

	return nil
}
