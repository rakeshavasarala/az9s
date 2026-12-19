package auth

import (
	"fmt"
	"os"
	"strings"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore"
	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
)

func AllowedTenants(tenantIDs []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, id := range tenantIDs {
		if id == "" || seen[id] {
			continue
		}
		seen[id] = true
		out = append(out, id)
	}
	return out
}

func Credential(kind, tenantID string, allowed []string) (azcore.TokenCredential, error) {
	if kind == "" {
		kind = "cli"
	}
	switch kind {
	case "cli":
		return azidentity.NewAzureCLICredential(&azidentity.AzureCLICredentialOptions{
			TenantID:                   tenantID,
			AdditionallyAllowedTenants: allowed,
		})
	case "env":
		if len(allowed) > 0 {
			_ = os.Setenv("AZURE_ADDITIONALLY_ALLOWED_TENANTS", strings.Join(allowed, ";"))
		}
		return azidentity.NewEnvironmentCredential(nil)
	case "device":
		return azidentity.NewDeviceCodeCredential(&azidentity.DeviceCodeCredentialOptions{
			TenantID:                   tenantID,
			AdditionallyAllowedTenants: allowed,
		})
	case "azd":
		return azidentity.NewAzureDeveloperCLICredential(&azidentity.AzureDeveloperCLICredentialOptions{
			TenantID:                   tenantID,
			AdditionallyAllowedTenants: allowed,
		})
	default:
		return nil, fmt.Errorf("unknown credential %q", kind)
	}
}

const ARMScope = "https://management.azure.com/.default"
