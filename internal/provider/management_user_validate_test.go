/*
Copyright (c) 2026 Dell Inc., or its subsidiaries. All Rights Reserved.

Licensed under the Mozilla Public License Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://mozilla.org/MPL/2.0/


Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package provider

import (
	"context"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

// mgmtUserConfig builds a management user configuration. A nil password is null; unknownPassword marks it unknown,
// which is how Terraform passes `password = var.x` (or any computed value) during validation.
func validateMgmtUser(t *testing.T, userType, name string, password *string, unknownPassword bool) []string {
	t.Helper()
	ctx := context.Background()
	r := &ManagementUserResource{}
	schemaResp := &resource.SchemaResponse{}
	r.Schema(ctx, resource.SchemaRequest{}, schemaResp)
	objType := schemaResp.Schema.Type().TerraformType(ctx).(tftypes.Object)

	vals := map[string]tftypes.Value{}
	for attr, typ := range objType.AttributeTypes {
		vals[attr] = tftypes.NewValue(typ, nil)
	}
	vals["type"] = tftypes.NewValue(tftypes.String, userType)
	vals["name"] = tftypes.NewValue(tftypes.String, name)
	switch {
	case unknownPassword:
		vals["password"] = tftypes.NewValue(tftypes.String, tftypes.UnknownValue)
	case password != nil:
		vals["password"] = tftypes.NewValue(tftypes.String, *password)
	}

	req := resource.ValidateConfigRequest{Config: tfsdk.Config{Schema: schemaResp.Schema, Raw: tftypes.NewValue(objType, vals)}}
	resp := &resource.ValidateConfigResponse{}
	r.ValidateConfig(ctx, req, resp)
	var errs []string
	for _, d := range resp.Diagnostics.Errors() {
		errs = append(errs, d.Summary())
	}
	return errs
}

func strPtr(s string) *string { return &s }

func TestManagementUserValidateConfig_PasswordFromVariable(t *testing.T) {
	if errs := validateMgmtUser(t, ManagementUserTypeLocal, "localuser1", nil, true); len(errs) != 0 {
		t.Fatalf("unknown password (from a variable) must not fail validation, got %v", errs)
	}
}

func TestManagementUserValidateConfig_LiteralPassword(t *testing.T) {
	if errs := validateMgmtUser(t, ManagementUserTypeLocal, "localuser1", strPtr("pass123"), false); len(errs) != 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}
}

func TestManagementUserValidateConfig_MissingPassword(t *testing.T) {
	errs := validateMgmtUser(t, ManagementUserTypeLocal, "localuser1", nil, false)
	if len(errs) != 1 || !strings.Contains(errs[0], "Password is required for LOCAL_USER") {
		t.Fatalf("errors = %v, want 'Password is required for LOCAL_USER'", errs)
	}
}

func TestManagementUserValidateConfig_ADUserWithUnknownPassword(t *testing.T) {
	// An unknown value may resolve to null, so validation is deferred to the next walk.
	if errs := validateMgmtUser(t, "AD_LDAP_USER", "user@example.com", nil, true); len(errs) != 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}
}

func TestManagementUserValidateConfig_ADUserWithPassword(t *testing.T) {
	errs := validateMgmtUser(t, "AD_LDAP_USER", "user@example.com", strPtr("pass123"), false)
	if len(errs) != 1 || !strings.Contains(errs[0], "Password is not applicable") {
		t.Fatalf("errors = %v, want 'Password is not applicable'", errs)
	}
}
