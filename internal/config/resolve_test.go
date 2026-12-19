package config

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/rakeshavasarala/az9s/internal/model"
	"github.com/stretchr/testify/require"
)

func TestContextsFromAccounts(t *testing.T) {
	_, file, _, _ := runtime.Caller(0)
	root := filepath.Join(filepath.Dir(file), "..", "..")
	t.Setenv("PATH", filepath.Join(root, "testdata", "bin")+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	res, err := Resolve(Options{})
	require.NoError(t, err)
	require.Len(t, res.Contexts, 2)
	require.Equal(t, "contoso.example.internal", res.Current.ID)
	require.Equal(t, "00000000-0000-0000-0000-000000000011", res.Current.DefaultSubscription)
}

func TestMatchSubscriptionGlob(t *testing.T) {
	sub := model.Subscription{DisplayName: "fabrikam-lab", SubscriptionID: "00000000-0000-0000-0000-000000000012"}
	require.True(t, MatchSubscription(sub, []string{"fabrikam-*"}))
	require.False(t, MatchSubscription(sub, []string{"prod-*"}))
}
