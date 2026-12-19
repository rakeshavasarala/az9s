package dataplane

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

func TestACRCatalogAndTags(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, "2021-07-01", r.URL.Query().Get("api-version"))
		switch {
		case strings.HasSuffix(r.URL.Path, "/_catalog"):
			_, _ = w.Write(readFix(t, "catalog.json"))
		case strings.HasSuffix(r.URL.Path, "/_manifests"):
			_, _ = w.Write(readFix(t, "manifests.json"))
		default:
			_, _ = w.Write(readFix(t, "tags.json"))
		}
	}))
	t.Cleanup(srv.Close)
	cli := client.New(client.StaticCredential{}, client.Options{Endpoint: srv.URL})
	acr := NewACR(cli, srv.URL)
	repos, err := acr.Repositories(context.Background())
	require.NoError(t, err)
	require.Equal(t, []string{"production/alpine", "testing/alpine"}, repos)
	tags, err := acr.Tags(context.Background(), "production/alpine")
	require.NoError(t, err)
	require.Equal(t, "3.20", tags[0].Name)
	require.Equal(t, int64(2401606), tags[0].Size)
}

func TestLighthouseMessage(t *testing.T) {
	require.Contains(t, LighthouseMessage("00000000-0000-0000-0000-000000000002"), "az login --tenant 00000000-0000-0000-0000-000000000002")
}

func readFix(t *testing.T, name string) []byte {
	t.Helper()
	_, file, _, _ := runtime.Caller(0)
	b, err := os.ReadFile(filepath.Join(filepath.Dir(file), "..", "..", "..", "testdata", "fixtures", "acr", name))
	require.NoError(t, err)
	return b
}
