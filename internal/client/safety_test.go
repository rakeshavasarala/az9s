package client

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestWritesStayInComputeViews(t *testing.T) {
	_, file, _, _ := runtime.Caller(0)
	root := filepath.Join(filepath.Dir(file), "..", "resource")
	err := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return err
		}
		b, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		src := string(b)
		base := filepath.Base(path)
		if strings.Contains(src, "Mutates: true") {
			require.Contains(t, []string{"power.go"}, base)
		}
		require.NotContains(t, src, "http.MethodPut")
		require.NotContains(t, src, "http.MethodDelete")
		require.NotContains(t, src, "http.MethodPost")
		return nil
	})
	require.NoError(t, err)
}
