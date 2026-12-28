package provider

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

// configure runs the provider's Configure with the given api_url; nil leaves it unset.
func configure(t *testing.T, apiURL interface{}) *provider.ConfigureResponse {
	t.Helper()
	ctx := context.Background()
	p := New("test")()

	var schema provider.SchemaResponse
	p.Schema(ctx, provider.SchemaRequest{}, &schema)

	req := provider.ConfigureRequest{Config: tfsdk.Config{
		Schema: schema.Schema,
		Raw: tftypes.NewValue(schema.Schema.Type().TerraformType(ctx), map[string]tftypes.Value{
			"api_token": tftypes.NewValue(tftypes.String, "nim_x"),
			"api_url":   tftypes.NewValue(tftypes.String, apiURL),
		}),
	}}
	resp := &provider.ConfigureResponse{}
	p.Configure(ctx, req, resp)
	return resp
}

func TestConfigureRequiresTheAPIURL(t *testing.T) {
	t.Setenv("NIMISTO_API_URL", "")

	resp := configure(t, nil)
	if resp.Diagnostics.ErrorsCount() != 1 || resp.Diagnostics.Errors()[0].Summary() != "Missing API URL" {
		t.Errorf("expected the missing API URL to be reported, got %v", resp.Diagnostics)
	}
	if resp.ResourceData != nil {
		t.Error("no client must be built without an API URL")
	}
}

func TestConfigureTakesTheAPIURLFromEitherSource(t *testing.T) {
	t.Setenv("NIMISTO_API_URL", "")
	if resp := configure(t, "https://api.example.com/v1"); resp.Diagnostics.HasError() || resp.ResourceData == nil {
		t.Errorf("api_url from the configuration: %v", resp.Diagnostics)
	}

	t.Setenv("NIMISTO_API_URL", "https://api.example.com/v1")
	if resp := configure(t, nil); resp.Diagnostics.HasError() || resp.ResourceData == nil {
		t.Errorf("api_url from the environment: %v", resp.Diagnostics)
	}
}
