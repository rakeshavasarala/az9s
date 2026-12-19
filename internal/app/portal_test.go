package app

import (
	"testing"

	"github.com/rakeshavasarala/az9s/internal/model"
	"github.com/stretchr/testify/require"
)

func TestPortalURLTenantAware(t *testing.T) {
	cloud := model.CloudByName("AzureCloud")
	got := PortalURL(cloud, "00000000-0000-0000-0000-000000000001", "/subscriptions/00000000-0000-0000-0000-000000000013/resourceGroups/lab-rg")
	require.Equal(t, "https://portal.azure.com/#@00000000-0000-0000-0000-000000000001/resource/subscriptions/00000000-0000-0000-0000-000000000013/resourceGroups/lab-rg", got)
}
