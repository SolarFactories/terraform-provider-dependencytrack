// Package provider for Terraform for OWASP DependencyTrack https://dependencytrack.org
package provider

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"strings"

	dtrack "github.com/DependencyTrack/client-go"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
)

// Ensure satisfies various provider interfaces.
var (
	_ provider.Provider = &dependencyTrackProvider{}
)

type (
	dependencyTrackProvider struct {
		// Version is set to the provider version on release, "dev" when the
		// provider is built and ran locally, and "test" when running acceptance
		// testing.
		version string
	}

	dependencyTrackProviderModel struct {
		Host    types.String                          `tfsdk:"host"`
		Key     types.String                          `tfsdk:"key"`
		Auth    *providerAuthModel                    `tfsdk:"auth"`
		RootCA  types.String                          `tfsdk:"root_ca"`
		MTLS    *dependencyTrackProviderMtlsModel     `tfsdk:"mtls"`
		Headers []dependencyTrackProviderHeadersModel `tfsdk:"headers"`
	}

	dependencyTrackProviderHeadersModel struct {
		Name  types.String `tfsdk:"name"`
		Value types.String `tfsdk:"value"`
	}

	dependencyTrackProviderMtlsModel struct {
		KeyPath  types.String `tfsdk:"key_path"`
		CertPath types.String `tfsdk:"cert_path"`
	}

	providerAuthModel struct {
		Type   types.String `tfsdk:"type"`
		Key    types.String `tfsdk:"key"`
		Bearer types.String `tfsdk:"bearer"`
	}

	clientInfo struct {
		client *dtrack.Client
		semver *Semver
	}
)

func (p *dependencyTrackProvider) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "dependencytrack"
	resp.Version = p.version
}

func (*dependencyTrackProvider) Schema(_ context.Context, _ provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Interact with DependencyTrack.",
		Attributes: map[string]schema.Attribute{
			"host": schema.StringAttribute{
				Description: "URI for DependencyTrack API.",
				Required:    true,
			},
			"key": schema.StringAttribute{
				Description: "API Key for authentication to DependencyTrack. " +
					"Must have permissions for all attempted actions. " +
					"Set to 'OS_ENV' to read from 'DEPENDENCYTRACK_API_KEY' environment variable. " +
					"If unset, then 'auth' block must be provided.",
				Optional:  true,
				Sensitive: true,
			},
			"headers": schema.ListNestedAttribute{
				Description: "Add additional headers to client API requests. Useful for proxy authentication.",
				Optional:    true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"name": schema.StringAttribute{
							Description: "Name of the header to specify.",
							Required:    true,
						},
						"value": schema.StringAttribute{
							Description: "Value of the header to specify.",
							Required:    true,
						},
					},
				},
			},
			"auth": schema.SingleNestedAttribute{
				Description: "Auth credentials to use to connect to DependencyTrack API. Must be provided if root 'key' attribute is not provided.",
				Optional:    true,
				Attributes: map[string]schema.Attribute{
					"type": schema.StringAttribute{
						Description: "The authentication method to use. Valid values are: 'NONE', 'KEY', 'BEARER'.",
						Required:    true,
					},
					"key": schema.StringAttribute{
						Description: "API Key for DependencyTrack. Set to 'OS_ENV' to read from 'DEPENDENCYTRACK_API_KEY' environment variable. " +
							"Must be provided if 'type' is set to 'KEY'.",
						Optional:  true,
						Sensitive: true,
					},
					"bearer": schema.StringAttribute{
						Description: "Bearer token from DependencyTrack. Must be provided if 'type' is set to 'BEARER'.",
						Optional:    true,
						Sensitive:   true,
					},
				},
			},
			"root_ca": schema.StringAttribute{
				Description: "Root CA Certificate(s) used for TLS connection to DependencyTrack API in PEM format.",
				Optional:    true,
			},
			"mtls": schema.SingleNestedAttribute{
				Description: "Client Key and Certificate paths to use for mTLS connection to DependencyTrack API.",
				Optional:    true,
				Attributes: map[string]schema.Attribute{
					"key_path": schema.StringAttribute{
						Description: "Path to the file containing the client key.",
						Required:    true,
					},
					"cert_path": schema.StringAttribute{
						Description: "Path to the file containing the client certificate.",
						Required:    true,
					},
				},
			},
		},
	}
}

func (p *dependencyTrackProvider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	// Get provider data from config.
	var config dependencyTrackProviderModel
	diags := req.Config.Get(ctx, &config)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	info := p.configureImpl(ctx, config, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.DataSourceData = *info
	resp.ResourceData = *info

	tflog.Debug(ctx, "Configured DependencyTrack client", map[string]any{
		"success": true,
	})
}

func (*dependencyTrackProvider) Resources(_ context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		NewProjectResource,
		NewProjectPropertyResource,
		NewTeamResource,
		NewTeamPermissionResource,
		NewTeamAPIKeyResource,
		NewConfigPropertyResource,
		NewConfigPropertiesResource,
		NewRepositoryResource,
		NewOidcGroupResource,
		NewOidcGroupMappingResource,
		NewTeamPermissionsResource,
		NewPolicyResource,
		NewPolicyConditionResource,
		NewPolicyProjectResource,
		NewPolicyTagResource,
		NewACLMappingResource,
		NewLDAPTeamMappingResource,
		NewTagResource,
		NewTagProjectsResource,
		NewTagPoliciesResource,
		NewComponentResource,
		NewComponentPropertyResource,
		NewUserResource,
		NewUserTeamResource,
		NewUserPermissionResource,
		NewOIDCUserResource,
		NewLDAPUserResource,
		NewNotificationPublisherResource,
		NewNotificationRuleResource,
		NewNotificationRuleProjectResource,
		NewNotificationRuleTeamResource,
		NewTagNotificationRulesResource,
		NewVulnerabilityPolicyResource,
		NewSecretResource,
		NewExtensionConfigResource,
	}
}

func (*dependencyTrackProvider) DataSources(_ context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{
		NewProjectDataSource,
		NewProjectPropertyDataSource,
		NewTeamDataSource,
		NewConfigPropertyDataSource,
		NewComponentsDataSource,
		NewOidcAvailableDataSource,
		NewOidcGroupMappingsDataSource,
		NewOidcUsersDataSource,
		NewOidcLoginDataSource,
		NewLicenseGroupDataSource,
		NewLicenseDataSource,
		NewPermissionsDataSource,
		NewNotificationPublisherDataSource,
		NewSecretMetadataDataSource,
		NewExtensionPointsDataSource,
		NewExtensionsDataSource,
		NewExtensionConfigDataSource,
		NewProjectPropertiesDataSource,
	}
}

func New(version string) func() provider.Provider {
	return func() provider.Provider {
		return &dependencyTrackProvider{
			version: version,
		}
	}
}

func (*dependencyTrackProvider) configureImpl(ctx context.Context, config dependencyTrackProviderModel, diags *diag.Diagnostics) *clientInfo {
	host := config.Host.ValueString()
	if host == "" {
		diags.AddAttributeError(
			path.Root("host"),
			"Missing DependencyTrack Host",
			"Host for DependencyTrack was provided, but it was empty.",
		)
	}
	authClientOption := getAuthClientOption(config, diags)
	httpClient := getHTTPClient(config, diags)

	if diags.HasError() {
		return nil
	}

	tflog.Debug(ctx, "Creating DependencyTrack client")
	client, err := dtrack.NewClient(host, dtrack.WithHttpClient(httpClient), authClientOption)
	if err != nil {
		diags.AddError(
			"Unable to Create DependencyTrack API Client",
			"An Unexpected error occurred when creating the DependencyTrack API Client. "+err.Error(),
		)
		return nil
	}

	version, err := client.About.Get(ctx)
	if err != nil {
		diags.AddError(
			"Unable to retrieve DependencyTrack API Version",
			"Error from: "+err.Error(),
		)
		return nil
	}
	semver, err := ParseSemver(version.Version)
	if err != nil {
		diags.AddError(
			"Unable to parse DependencyTrack API Version",
			"Error from: "+err.Error(),
		)
		return nil
	}

	info := clientInfo{
		client: client,
		semver: semver,
	}
	return &info
}

func getHTTPClient(config dependencyTrackProviderModel, diagnostics *diag.Diagnostics) *http.Client {
	headers := loadHeaders(config.Headers, diagnostics)
	if diagnostics.HasError() {
		return nil
	}

	// Set mTLS variables from Config.
	clientCertFile := ""
	clientKeyFile := ""
	rootCAs := config.RootCA.ValueString()
	if config.MTLS != nil {
		clientCertFile = config.MTLS.CertPath.ValueString()
		clientKeyFile = config.MTLS.KeyPath.ValueString()
	}

	httpClient, err := NewHTTPClient(headers, []byte(rootCAs), clientCertFile, clientKeyFile)
	if err != nil {
		diagnostics.AddError(
			"Unable to Create HTTP Client",
			"An unexpected error occurred when creating the HTTP Client in error: "+err.Error(),
		)
		return nil
	}
	return httpClient
}

func loadHeaders(modelHeaders []dependencyTrackProviderHeadersModel, diagnostics *diag.Diagnostics) []Header {
	headers := make([]Header, 0, len(modelHeaders))
	for _, header := range modelHeaders {
		name := header.Name.ValueString()
		value := header.Value.ValueString()
		if name == "" || value == "" {
			diagnostics.AddAttributeError(
				path.Root("headers"),
				"Missing header attributes",
				fmt.Sprintf("Found Header Name: '%s', and Value: '%s'.", name, value),
			)
			continue
		}
		headers = append(headers, Header{name, value})
	}
	return headers
}

func getAuthClientOption(config dependencyTrackProviderModel, diagnostics *diag.Diagnostics) dtrack.ClientOption {
	if !config.Key.IsNull() && !config.Key.IsUnknown() {
		key := getAPIKey(config.Key, diagnostics)
		return dtrack.WithAPIKey(key)
	}
	if config.Auth == nil {
		diagnostics.AddAttributeError(
			path.Root("auth"),
			"Missing authentication configuration.",
			"If 'key' is not provided, then 'auth' block is required.",
		)
		return nopClientOption
	}
	switch config.Auth.Type.ValueString() {
	case "NONE":
		return nopClientOption
	case "KEY":
		{
			key := getAPIKey(config.Auth.Key, diagnostics)
			return dtrack.WithAPIKey(key)
		}
	case "BEARER":
		{
			bearer := config.Auth.Bearer.ValueString()
			bearer = strings.TrimPrefix(bearer, "Bearer ")
			return dtrack.WithBearerToken(bearer)
		}
	default:
		{
			diagnostics.AddAttributeError(
				path.Root("auth.type"),
				"Invalid auth type provided.",
				fmt.Sprintf("Unexpected value of: '%s'", config.Auth.Type.ValueString()),
			)
			return nopClientOption
		}
	}
}

func getAPIKey(value types.String, diagnostics *diag.Diagnostics) string {
	key := value.ValueString()
	// If key is the magic value 'OS_ENV', load from environment variable.
	if key == "OS_ENV" {
		key = os.Getenv("DEPENDENCYTRACK_API_KEY")
	}
	if key == "" {
		diagnostics.AddAttributeError(
			path.Root("key"),
			"Missing DependencyTrack API Key",
			"API Key for DependencyTrack was provided, but it was empty.",
		)
		return ""
	}
	return key
}

func nopClientOption(_ *dtrack.Client) error {
	return nil
}
