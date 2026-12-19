package arg

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/rakeshavasarala/az9s/internal/client"
	"github.com/stretchr/testify/require"
)

func TestBatchesOverThousand(t *testing.T) {
	ids := make([]string, 1001)
	for i := range ids {
		ids[i] = "sub"
	}
	got := Batches(ids, 1000)
	require.Len(t, got, 2)
	require.Len(t, got[0], 1000)
	require.Len(t, got[1], 1)
}

func TestQueryPagingAndQuota(t *testing.T) {
	var calls int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, "/providers/Microsoft.ResourceGraph/resources", r.URL.Path)
		require.Equal(t, "2024-04-01", r.URL.Query().Get("api-version"))
		body, _ := io.ReadAll(r.Body)
		var req map[string]any
		require.NoError(t, json.Unmarshal(body, &req))
		w.Header().Set("x-ms-user-quota-remaining", "12")
		w.Header().Set("x-ms-user-quota-resets-after", "00:00:04")
		calls++
		opts, _ := req["options"].(map[string]any)
		if opts["$skipToken"] == "fixtureSkipTokenPage2" {
			_, _ = w.Write(readFixture(t, "page2.json"))
			return
		}
		_, _ = w.Write(readFixture(t, "page1.json"))
	}))
	t.Cleanup(srv.Close)
	cli := client.New(client.StaticCredential{}, client.Options{Endpoint: srv.URL})
	api := New(cli)
	page1, err := api.Query(context.Background(), Query{Text: "resources", Subscriptions: []string{"00000000-0000-0000-0000-000000000011"}})
	require.NoError(t, err)
	require.Equal(t, "fixtureSkipTokenPage2", page1.SkipToken)
	page2, err := api.Query(context.Background(), Query{Text: "resources", SkipToken: page1.SkipToken, Subscriptions: []string{"00000000-0000-0000-0000-000000000011"}})
	require.NoError(t, err)
	require.Empty(t, page2.SkipToken)
	require.Equal(t, 2, calls)
	require.Equal(t, 12, cli.Quota().ARGRemaining)
}

func TestRetry429(t *testing.T) {
	var calls int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		if calls == 1 {
			w.Header().Set("Retry-After", "0")
			w.WriteHeader(http.StatusTooManyRequests)
			_, _ = w.Write([]byte(`{"error":{"code":"TooManyRequests","message":"slow down"}}`))
			return
		}
		_, _ = w.Write(readFixture(t, "query.json"))
	}))
	t.Cleanup(srv.Close)
	cli := client.New(client.StaticCredential{}, client.Options{Endpoint: srv.URL})
	_, err := New(cli).Query(context.Background(), Query{Text: "resources"})
	require.NoError(t, err)
	require.Equal(t, 2, calls)
}

func TestResourceQueriesUseDocumentedTables(t *testing.T) {
	rg := ResourceGroupsQuery("", "", "env=prod")
	require.Contains(t, rg, "resourcecontainers")
	require.Contains(t, rg, "microsoft.resources/subscriptions/resourcegroups")
	require.Contains(t, rg, "tags['env']")
	res := ResourcesQuery("00000000-0000-0000-0000-000000000011", "app-prod-rg", "microsoft.storage/storageaccounts", "")
	require.Contains(t, res, "resources")
	require.Contains(t, res, "microsoft.storage/storageaccounts")
}

func readFixture(t *testing.T, name string) []byte {
	t.Helper()
	_, file, _, _ := runtime.Caller(0)
	b, err := os.ReadFile(filepath.Join(filepath.Dir(file), "..", "..", "..", "testdata", "fixtures", "arg", name))
	require.NoError(t, err)
	return b
}
