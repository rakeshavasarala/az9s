package resource

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/rakeshavasarala/az9s/internal/client"
	"github.com/rakeshavasarala/az9s/internal/client/arg"
	"github.com/rakeshavasarala/az9s/internal/client/arm"
	"github.com/rakeshavasarala/az9s/internal/config"
	"github.com/stretchr/testify/require"
)

func TestM1Views(t *testing.T) {
	b := testBackend(t)
	ctx := context.Background()

	subs, err := NewSub(b).List(ctx, Scope{}, "")
	require.NoError(t, err)
	require.Len(t, subs.Rows, 2)
	require.Equal(t, "lighthouse", subs.Rows[1].Cells[3])

	rgs, err := NewRG(b).List(ctx, Scope{}, "")
	require.NoError(t, err)
	require.Equal(t, "app-prod-rg", rgs.Rows[0].Cells[0])
	require.Equal(t, "4", rgs.Rows[0].Cells[3])

	res, err := NewRes(b).List(ctx, Scope{}, "")
	require.NoError(t, err)
	require.Len(t, res.Rows, 3)
	view, _, ok := NewRes(b).Child(res.Rows[0])
	require.True(t, ok)
	require.Equal(t, "describe", view)

	vms, err := NewVM(b).List(ctx, Scope{}, "")
	require.NoError(t, err)
	require.Len(t, vms.Rows, 2)
	require.Equal(t, "running", vms.Rows[0].Cells[3])
	require.Equal(t, "10.0.1.4", vms.Rows[0].Cells[5])

	child, scope, ok := NewVM(b).Child(vms.Rows[0])
	require.True(t, ok)
	require.Equal(t, "vmdisk", child)
	disks, err := NewVMDisk(b).List(ctx, scope, "")
	require.NoError(t, err)
	require.GreaterOrEqual(t, len(disks.Rows), 2)

	sets, err := NewVMSS(b).List(ctx, Scope{}, "")
	require.NoError(t, err)
	require.Equal(t, "Uniform", sets.Rows[0].Cells[4])
	_, instScope, ok := NewVMSS(b).Child(sets.Rows[0])
	require.True(t, ok)
	inst, err := NewVMSSInst(b).List(ctx, instScope, "")
	require.NoError(t, err)
	require.Len(t, inst.Rows, 2)

	clusters, err := NewAKS(b).List(ctx, Scope{}, "")
	require.NoError(t, err)
	require.Equal(t, "1.31.2", clusters.Rows[0].Cells[2])
	require.Equal(t, "2", clusters.Rows[0].Cells[4])
	_, poolScope, ok := NewAKS(b).Child(clusters.Rows[0])
	require.True(t, ok)
	pools, err := NewAKSPool(b).List(ctx, poolScope, "")
	require.NoError(t, err)
	require.Equal(t, "system", pools.Rows[0].Cells[0])

	regs, err := NewACR(b).List(ctx, Scope{}, "")
	require.NoError(t, err)
	require.Equal(t, "contosoprodacr", regs.Rows[0].Cells[0])
	_, repoScope, ok := NewACR(b).Child(regs.Rows[0])
	require.True(t, ok)
	repos, err := NewACRRepo(b).List(ctx, repoScope, "")
	require.NoError(t, err)
	require.Equal(t, "production/alpine", repos.Rows[0].Cells[0])
	_, tagScope, ok := NewACRRepo(b).Child(repos.Rows[0])
	require.True(t, ok)
	tagScope = tagScope.With("loginServer", repoScope.Get("loginServer")).With("subscription", repoScope.Get("subscription"))
	tags, err := NewACRTag(b).List(ctx, tagScope, "")
	require.NoError(t, err)
	require.Equal(t, "3.20", tags.Rows[0].Cells[0])
	require.Contains(t, tags.Rows[0].Cells[2], "MiB")

	act, err := NewActivity(b).List(ctx, AZScope(map[string]string{"subscription": "00000000-0000-0000-0000-000000000011", "resourceGroup": "app-prod-rg"}), "")
	require.NoError(t, err)
	require.NotEmpty(t, act.Rows)
}

func TestDedicatedViewFallsBackInM1(t *testing.T) {
	require.Equal(t, "vm", DedicatedView("microsoft.compute/virtualmachines"))
}

func TestLighthouseACRMessage(t *testing.T) {
	b := testBackend(t)
	_, err := b.Subscriptions(context.Background())
	require.NoError(t, err)
	page, err := NewACRRepo(b).List(context.Background(), AZScope(map[string]string{
		"subscription": "00000000-0000-0000-0000-000000000013",
		"loginServer":  "fabrikamlabacr.azurecr.io",
	}), "")
	require.NoError(t, err)
	require.Contains(t, page.Rows[0].Cells[0], "az login --tenant 00000000-0000-0000-0000-000000000002")
}

func TestReadOnlyHidesPowerActions(t *testing.T) {
	b := testBackend(t)
	row := Row{Key: "/subscriptions/00000000-0000-0000-0000-000000000011/resourceGroups/app-prod-rg/providers/Microsoft.Compute/virtualMachines/contoso-web-vm", Object: map[string]any{"name": "contoso-web-vm"}}
	acts := NewVM(b).Actions(row, Capabilities{ReadOnly: true, WritesEnabled: false})
	for _, a := range acts {
		require.False(t, a.Mutates)
	}
	acts = NewVM(b).Actions(row, Capabilities{WritesEnabled: true})
	found := false
	for _, a := range acts {
		if a.Binding == "deallocate" {
			found = true
		}
	}
	require.True(t, found)
}

func testBackend(t *testing.T) *Backend {
	t.Helper()
	srv := fixtureServer(t)
	t.Setenv("AZ9S_ACR_ENDPOINT", srv.URL)
	cli := client.New(client.StaticCredential{}, client.Options{Endpoint: srv.URL, TenantID: "00000000-0000-0000-0000-000000000001"})
	b := &Backend{
		Current:  config.Context{ID: "contoso", TenantID: "00000000-0000-0000-0000-000000000001"},
		Contexts: []config.Context{{ID: "contoso", TenantID: "00000000-0000-0000-0000-000000000001", Credential: "cli"}},
		Sessions: []Session{{Client: cli, ARG: arg.New(cli), ARM: arm.New(cli)}},
		Views:    map[string]Resource{},
	}
	b.Views = Registry(b)
	return b
}

func fixtureServer(t *testing.T) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("/subscriptions", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(readFix(t, "arm", "subscriptions.json"))
	})
	mux.HandleFunc("/providers/Microsoft.ResourceGraph/resources", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Query string `json:"query"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		switch {
		case strings.Contains(body.Query, "resourcegroups"):
			_, _ = w.Write(readFix(t, "arg", "resourcegroups.json"))
		case strings.Contains(body.Query, "osDisk=properties.storageProfile.osDisk"):
			_, _ = w.Write(readFix(t, "arg", "vm-children.json"))
		case strings.Contains(body.Query, "microsoft.compute/virtualmachinescalesets/virtualmachines") || strings.Contains(body.Query, "properties.virtualMachineScaleSet.id"):
			_, _ = w.Write(readFix(t, "arg", "vmss-instances.json"))
		case strings.Contains(body.Query, "microsoft.compute/virtualmachinescalesets"):
			_, _ = w.Write(readFix(t, "arg", "vmss.json"))
		case strings.Contains(body.Query, "microsoft.compute/virtualmachines"):
			_, _ = w.Write(readFix(t, "arg", "vms.json"))
		case strings.Contains(body.Query, "microsoft.containerservice/managedclusters"):
			_, _ = w.Write(readFix(t, "arg", "aks.json"))
		case strings.Contains(body.Query, "microsoft.containerregistry/registries"):
			_, _ = w.Write(readFix(t, "arg", "acr.json"))
		default:
			_, _ = w.Write(readFix(t, "arg", "resources.json"))
		}
	})
	mux.HandleFunc("/acr/v1/_catalog", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(readFix(t, "acr", "catalog.json"))
	})
	mux.HandleFunc("/acr/v1/", func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.URL.Path, "/_manifests") {
			_, _ = w.Write(readFix(t, "acr", "manifests.json"))
			return
		}
		_, _ = w.Write(readFix(t, "acr", "tags.json"))
	})
	mux.HandleFunc("/subscriptions/", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(readFix(t, "arm", "activity.json"))
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv
}

func readFix(t *testing.T, parts ...string) []byte {
	t.Helper()
	_, file, _, _ := runtime.Caller(0)
	b, err := os.ReadFile(filepath.Join(append([]string{filepath.Dir(file), "..", "..", "testdata", "fixtures"}, parts...)...))
	require.NoError(t, err)
	return b
}
