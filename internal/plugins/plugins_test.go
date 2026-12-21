package plugins

import (
	"testing"

	"github.com/rakeshavasarala/az9s/internal/config"
	"github.com/stretchr/testify/require"
)

func TestPluginEnv(t *testing.T) {
	env, err := Env(config.Context{TenantID: "tid"}, "sub-1")
	require.NoError(t, err)
	require.Equal(t, "tid", env["AZURE_TENANT_ID"])
	require.Equal(t, "sub-1", env["AZURE_SUBSCRIPTION_ID"])
	require.Nil(t, Defaults())
	require.Contains(t, Reserved(), "Ctrl-p")
	require.Contains(t, Reserved(), "Ctrl-v")
}
