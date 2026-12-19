package auth

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestListAccountsFromFakeAZ(t *testing.T) {
	_, file, _, _ := runtime.Caller(0)
	root := filepath.Join(filepath.Dir(file), "..", "..")
	t.Setenv("PATH", filepath.Join(root, "testdata", "bin")+string(os.PathListSeparator)+os.Getenv("PATH"))
	accounts, err := ListAccounts()
	require.NoError(t, err)
	require.Len(t, accounts, 3)
	require.Equal(t, "00000000-0000-0000-0000-000000000001", accounts[0].TenantID)
	require.True(t, accounts[0].IsDefault)
	require.Equal(t, "ada@contoso.example.internal", accounts[0].User.Name)
}

func TestAllowedTenantsNeverWildcard(t *testing.T) {
	got := AllowedTenants([]string{"00000000-0000-0000-0000-000000000001", "00000000-0000-0000-0000-000000000001"})
	require.Equal(t, []string{"00000000-0000-0000-0000-000000000001"}, got)
}
