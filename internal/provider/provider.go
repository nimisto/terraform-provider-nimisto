package provider

import (
	"context"
	"os"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/nimisto/terraform-provider-nimisto/internal/api"
)

var _ provider.Provider = &NimistoProvider{}

type NimistoProvider struct {
	version string
}

type NimistoProviderModel struct {
	APIToken types.String `tfsdk:"api_token"`
	APIUrl   types.String `tfsdk:"api_url"`
}

func New(version string) func() provider.Provider {
	return func() provider.Provider {
		return &NimistoProvider{version: version}
	}
}

func (p *NimistoProvider) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "nimisto"
	resp.Version = p.version
}

func (p *NimistoProvider) Schema(_ context.Context, _ provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manage DNS zones, records and DNSSEC signing on a Nimisto panel through its REST API.",
		Attributes: map[string]schema.Attribute{
			"api_token": schema.StringAttribute{
				MarkdownDescription: "API token used for every call. Create one under " +
					"**Account > API Keys** in your panel, on an account with API access, " +
					"and grant it the scopes the configuration needs: `zones.read` and `zones.write` for zones and " +
					"DNSSEC, `records.read` and `records.write` for records. May also be supplied through the " +
					"`NIMISTO_API_TOKEN` environment variable, which keeps the token out of the configuration; a " +
					"value set here wins over the variable.",
				Optional:  true,
				Sensitive: true,
			},
			"api_url": schema.StringAttribute{
				MarkdownDescription: "Base URL of the REST API of your panel, for example `https://api.dns.example.com/v1`. " +
					"Required: there is no default. May also be supplied through the `NIMISTO_API_URL` environment variable; a value set here wins " +
					"over the variable.",
				Optional: true,
			},
		},
	}
}

func (p *NimistoProvider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	var config NimistoProviderModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	token := os.Getenv("NIMISTO_API_TOKEN")
	if !config.APIToken.IsNull() {
		token = config.APIToken.ValueString()
	}

	apiUrl := os.Getenv("NIMISTO_API_URL")
	if !config.APIUrl.IsNull() {
		apiUrl = config.APIUrl.ValueString()
	}

	if token == "" {
		resp.Diagnostics.AddError(
			"Missing API Token",
			"Set api_token in provider config or NIMISTO_API_TOKEN environment variable.",
		)
		return
	}

	if apiUrl == "" {
		resp.Diagnostics.AddError(
			"Missing API URL",
			"Set api_url in provider config or NIMISTO_API_URL environment variable to the API of your panel, "+
				"for example https://api.dns.example.com/v1.",
		)
		return
	}

	client := api.NewClient(apiUrl, token)
	resp.DataSourceData = client
	resp.ResourceData = client
}

func (p *NimistoProvider) Resources(_ context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		NewZoneResource,
		NewRecordResource,
		NewDNSSECResource,
	}
}

func (p *NimistoProvider) DataSources(_ context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{
		NewZoneDataSource,
	}
}
