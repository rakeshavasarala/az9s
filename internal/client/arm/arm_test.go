package arm

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/rakeshavasarala/az9s/internal/client"
	"github.com/stretchr/testify/require"
)

func TestSubscriptionsLighthouse(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.True(t, strings.HasPrefix(r.URL.Path, "/subscriptions"))
		require.Equal(t, SubscriptionsAPIVersion, r.URL.Query().Get("api-version"))
		_, _ = w.Write(readFixture(t, "subscriptions.json"))
	}))
	t.Cleanup(srv.Close)
	cli := client.New(client.StaticCredential{}, client.Options{Endpoint: srv.URL})
	subs, err := New(cli).Subscriptions(context.Background())
	require.NoError(t, err)
	require.Len(t, subs, 2)
	require.Equal(t, "direct", subs[0].Via())
	require.Equal(t, "lighthouse", subs[1].Via())
	require.Equal(t, "00000000-0000-0000-0000-000000000002", subs[1].TenantID)
}

func TestActivityFilter(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Contains(t, r.URL.Path, "/providers/Microsoft.Insights/eventtypes/management/values")
		require.Equal(t, ActivityLogAPIVersion, r.URL.Query().Get("api-version"))
		filter := r.URL.Query().Get("$filter")
		require.Contains(t, filter, "eventTimestamp ge")
		require.Contains(t, filter, "resourceGroupName eq 'app-prod-rg'")
		_, _ = w.Write(readFixture(t, "activity.json"))
	}))
	t.Cleanup(srv.Close)
	cli := client.New(client.StaticCredential{}, client.Options{Endpoint: srv.URL})
	events, err := New(cli).Activity(context.Background(), ActivityQuery{
		SubscriptionID: "00000000-0000-0000-0000-000000000011",
		ResourceGroup:  "app-prod-rg",
	})
	require.NoError(t, err)
	require.Len(t, events, 1)
	require.Equal(t, "ada@contoso.example.internal", events[0].Caller)
}

func TestForbiddenMessage(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusForbidden)
		_, _ = w.Write(readFixture(t, "forbidden.json"))
	}))
	t.Cleanup(srv.Close)
	cli := client.New(client.StaticCredential{}, client.Options{Endpoint: srv.URL})
	_, err := New(cli).Subscriptions(context.Background())
	require.Error(t, err)
	require.Contains(t, client.UserMessage(err), "does not have authorization")
}

func readFixture(t *testing.T, name string) []byte {
	t.Helper()
	_, file, _, _ := runtime.Caller(0)
	b, err := os.ReadFile(filepath.Join(filepath.Dir(file), "..", "..", "..", "testdata", "fixtures", "arm", name))
	require.NoError(t, err)
	return b
}
