package app

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gdamore/tcell/v2"
	"github.com/rakeshavasarala/az9s/internal/config"
	"github.com/rakeshavasarala/tui9s/testkit"
	"github.com/stretchr/testify/require"
)

func TestGoldenSnapshots(t *testing.T) {
	h := startGoldenApp(t)
	h.waitContains(t, "contoso-prod")
	h.waitContains(t, "<?>help")
	h.snapshot(t, "res")

	h.injectRune('?')
	h.waitContains(t, "help")
	h.snapshot(t, "help")
	h.injectKey(tcell.KeyEscape)
	h.waitGone(t, "Global:")

	h.injectRune(':')
	h.waitContains(t, ":")
	h.snapshot(t, "command")
	h.injectKey(tcell.KeyEscape)
	h.waitContains(t, "Resources")
}

type goldenApp struct {
	app    *App
	screen tcell.SimulationScreen
}

func startGoldenApp(t *testing.T) *goldenApp {
	t.Helper()
	root := repoRoot(t)
	require.NoError(t, os.Chdir(root))
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	t.Setenv("PATH", filepath.Join(root, "testdata", "bin")+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("AZ9S_TOKEN", "fake-token")
	srv := fixtureServer(t)
	t.Setenv("AZ9S_ARM_ENDPOINT", srv.URL)

	file := config.DefaultFile()
	file.AZ9s.LogFile = filepath.Join(t.TempDir(), "az9s.log")
	file.AZ9s.UI.DefaultView = "res"
	cfg := config.Resolved{
		File: file,
		Current: config.Context{
			ID:         "contoso",
			TenantID:   "00000000-0000-0000-0000-000000000001",
			Credential: "cli",
			User:       "ada@contoso.example.internal",
			Source:     "az9s",
		},
		Contexts: []config.Context{{
			ID:         "contoso",
			TenantID:   "00000000-0000-0000-0000-000000000001",
			Credential: "cli",
			User:       "ada@contoso.example.internal",
		}},
	}
	application, err := New(cfg)
	require.NoError(t, err)

	screen := testkit.NewScreen(t, 160, 40)
	application.tv.SetScreen(screen)
	done := make(chan struct{})
	go func() {
		defer close(done)
		_ = application.Run()
	}()
	t.Cleanup(func() {
		application.tv.Stop()
		select {
		case <-done:
		case <-time.After(2 * time.Second):
		}
	})
	return &goldenApp{app: application, screen: screen}
}

func (h *goldenApp) injectRune(r rune) {
	h.screen.InjectKey(tcell.KeyRune, r, tcell.ModNone)
	time.Sleep(50 * time.Millisecond)
}

func (h *goldenApp) injectKey(key tcell.Key) {
	h.screen.InjectKey(key, 0, tcell.ModNone)
	time.Sleep(50 * time.Millisecond)
}

func (h *goldenApp) dump() string {
	var out string
	h.app.tv.QueueUpdate(func() {
		out = testkit.Dump(h.screen)
	})
	deadline := time.Now().Add(time.Second)
	for out == "" && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	return out
}

func (h *goldenApp) waitContains(t *testing.T, needle string) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	var last string
	for time.Now().Before(deadline) {
		last = h.dump()
		if strings.Contains(last, needle) {
			time.Sleep(120 * time.Millisecond)
			if strings.Contains(h.dump(), needle) {
				return
			}
		}
		time.Sleep(30 * time.Millisecond)
	}
	t.Fatalf("timed out waiting for %q\n%s", needle, last)
}

func (h *goldenApp) waitGone(t *testing.T, needle string) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	var last string
	for time.Now().Before(deadline) {
		last = h.dump()
		if !strings.Contains(last, needle) {
			return
		}
		time.Sleep(30 * time.Millisecond)
	}
	t.Fatalf("timed out waiting for %q to disappear\n%s", needle, last)
}

func (h *goldenApp) snapshot(t *testing.T, name string) {
	t.Helper()
	got := h.dump()
	path := filepath.Join(repoRoot(t), "testdata", "golden", name+".golden")
	if os.Getenv("AZ9S_UPDATE_GOLDEN") == "1" || os.Getenv("UPDATE_GOLDEN") == "1" {
		require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o755))
		require.NoError(t, os.WriteFile(path, []byte(got), 0o644))
	}
	testkit.AssertGolden(t, path, got)
}

func repoRoot(t *testing.T) string {
	t.Helper()
	wd, err := os.Getwd()
	require.NoError(t, err)
	dir := wd
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("go.mod not found")
		}
		dir = parent
	}
}

func fixtureServer(t *testing.T) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("/subscriptions", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(readFixture(t, "arm", "subscriptions.json"))
	})
	mux.HandleFunc("/providers/Microsoft.ResourceGraph/resources", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Query string `json:"query"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		if strings.Contains(body.Query, "resourcegroups") {
			_, _ = w.Write(readFixture(t, "arg", "resourcegroups.json"))
			return
		}
		_, _ = w.Write(readFixture(t, "arg", "resources.json"))
	})
	mux.HandleFunc("/subscriptions/", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(readFixture(t, "arm", "activity.json"))
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv
}

func readFixture(t *testing.T, parts ...string) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(append([]string{repoRoot(t), "testdata", "fixtures"}, parts...)...))
	require.NoError(t, err)
	return b
}
