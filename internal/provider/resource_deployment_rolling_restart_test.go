package provider

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"

	searchstaxClient "terraform-provider-searchstax/internal/client"

	"github.com/hashicorp/terraform-plugin-framework/path"
	frameworkresource "github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestRollingRestartTimeoutValidator(t *testing.T) {
	for _, tc := range []struct {
		name  string
		value types.String
		valid bool
	}{
		{"minutes", types.StringValue("90m"), true},
		{"hours", types.StringValue("2h"), true},
		{"combined", types.StringValue("1h30m"), true},
		{"null", types.StringNull(), true},
		{"unknown", types.StringUnknown(), true},
		{"zero", types.StringValue("0s"), false},
		{"negative", types.StringValue("-1m"), false},
		{"missing unit", types.StringValue("90"), false},
		{"empty", types.StringValue(""), false},
		{"overflow", types.StringValue("999999999999999999h"), false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var resp validator.StringResponse
			rollingRestartTimeoutValidator{}.ValidateString(context.Background(), validator.StringRequest{
				Path: path.Root("wait_timeout"), ConfigValue: tc.value,
			}, &resp)
			if resp.Diagnostics.HasError() == tc.valid {
				t.Fatalf("valid=%t, diagnostics=%v", tc.valid, resp.Diagnostics)
			}
		})
	}
}

type restartTestTransport func(*http.Request) (*http.Response, error)

func (f restartTestTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func TestRollingRestartResourceWaitTimeout(t *testing.T) {
	for _, operation := range []string{"create", "update", "timeout-only update"} {
		t.Run(operation, func(t *testing.T) {
			ctx := context.Background()
			requests := 0
			r := &deploymentRollingRestartResource{client: &searchstaxClient.Client{
				HostURL: "https://searchstax.test",
				HTTPClient: &http.Client{Transport: restartTestTransport(func(req *http.Request) (*http.Response, error) {
					requests++
					body := `{"message":"Restart queued"}`
					if req.Method == http.MethodGet {
						body = `{"status":"Restarting"}`
					}
					return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(body)), Header: make(http.Header)}, nil
				})},
			}}
			var schemaResp frameworkresource.SchemaResponse
			r.Schema(ctx, frameworkresource.SchemaRequest{}, &schemaResp)
			model := deploymentRollingRestartResourceModel{
				ID: types.StringValue("account/ss123"), AccountName: types.StringValue("account"),
				DeploymentUID: types.StringValue("ss123"), Solr: types.BoolValue(true),
				Zookeeper: types.BoolValue(false), WaitTimeout: types.StringValue("30m"),
				Triggers: types.MapNull(types.StringType), Message: types.StringValue("previous restart"),
			}
			state := tfsdk.State{Schema: schemaResp.Schema}
			if diags := state.Set(ctx, &model); diags.HasError() {
				t.Fatal(diags)
			}
			model.WaitTimeout = types.StringValue("1ns")
			if operation == "update" {
				model.Solr = types.BoolValue(false)
			}
			plan := tfsdk.Plan{Schema: schemaResp.Schema}
			if diags := plan.Set(ctx, &model); diags.HasError() {
				t.Fatal(diags)
			}
			if operation == "create" {
				resp := frameworkresource.CreateResponse{State: tfsdk.State{Schema: schemaResp.Schema}}
				r.Create(ctx, frameworkresource.CreateRequest{Plan: plan}, &resp)
				if !resp.Diagnostics.HasError() || !strings.Contains(resp.Diagnostics.Errors()[0].Detail(), "timed out after 1ns") {
					t.Fatalf("expected configured timeout on create, got %v", resp.Diagnostics)
				}
				return
			}
			resp := frameworkresource.UpdateResponse{State: tfsdk.State{Schema: schemaResp.Schema}}
			r.Update(ctx, frameworkresource.UpdateRequest{Plan: plan, State: state}, &resp)
			if operation == "update" {
				if !resp.Diagnostics.HasError() || !strings.Contains(resp.Diagnostics.Errors()[0].Detail(), "timed out after 1ns") {
					t.Fatalf("expected configured timeout on update, got %v", resp.Diagnostics)
				}
				return
			}
			if resp.Diagnostics.HasError() || requests != 0 {
				t.Fatalf("timeout-only update should not restart: requests=%d, diagnostics=%v", requests, resp.Diagnostics)
			}
			var updated deploymentRollingRestartResourceModel
			if diags := resp.State.Get(ctx, &updated); diags.HasError() {
				t.Fatal(diags)
			}
			if !updated.WaitTimeout.Equal(model.WaitTimeout) || updated.Message.ValueString() != "previous restart" {
				t.Fatalf("timeout-only update did not preserve state: %+v", updated)
			}
		})
	}
}

func TestAccDeploymentRollingRestartResource(t *testing.T) {
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: providerConfig + `
resource "searchstax_deployment_rolling_restart" "test" {
  account_name   = "test_account_name"
  deployment_uid = "ss123456"
  solr           = true
  zookeeper      = false
}`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet("searchstax_deployment_rolling_restart.test", "message"),
					resource.TestCheckResourceAttr("searchstax_deployment_rolling_restart.test", "wait_timeout", "30m"),
				),
			},
		},
	})
}
