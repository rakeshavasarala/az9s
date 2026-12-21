package plugins

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/rakeshavasarala/az9s/internal/config"
	"github.com/rakeshavasarala/tui9s/plugin"
)

func Defaults() []byte { return nil }

func Env(ctx config.Context, subscriptionID string) (map[string]string, error) {
	env := map[string]string{}
	if ctx.TenantID != "" {
		env["AZURE_TENANT_ID"] = ctx.TenantID
	}
	if subscriptionID != "" {
		env["AZURE_SUBSCRIPTION_ID"] = subscriptionID
	}
	return env, nil
}

func AppVarNames() []string { return []string{"TENANT_ID"} }

func AppVars(ctx config.Context) map[string]string {
	return map[string]string{"TENANT_ID": ctx.TenantID}
}

func Reserved() []string { return []string{"Ctrl-p", "Ctrl-v"} }

func Audit(e plugin.PluginAuditEntry) {
	path := config.AuditLogFile()
	if path == "" {
		return
	}
	_ = os.MkdirAll(filepath.Dir(path), 0o700)
	f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return
	}
	defer func() { _ = f.Close() }()
	_, _ = fmt.Fprintln(f, plugin.FormatAudit(e))
}
