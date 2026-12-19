package arm

import (
	"context"
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/rakeshavasarala/az9s/internal/client"
	"github.com/stretchr/testify/require"
)

func TestVMPowerDoesNotRetry(t *testing.T) {
	var calls int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		require.Equal(t, http.MethodPost, r.Method)
		require.Contains(t, r.URL.Path, "/start")
		require.Equal(t, ComputeAPIVersion, r.URL.Query().Get("api-version"))
		w.Header().Set("Retry-After", "0")
		w.WriteHeader(http.StatusTooManyRequests)
		_, _ = w.Write([]byte(`{"error":{"code":"TooManyRequests","message":"slow down"}}`))
	}))
	t.Cleanup(srv.Close)
	cli := client.New(client.StaticCredential{}, client.Options{Endpoint: srv.URL})
	err := New(cli).VMPower(context.Background(), "/subscriptions/00000000-0000-0000-0000-000000000011/resourceGroups/app-prod-rg/providers/Microsoft.Compute/virtualMachines/contoso-web-vm", "start")
	require.Error(t, err)
	require.Equal(t, 1, calls)
}

func TestVMPowerPollsAsync(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			w.Header().Set("Azure-AsyncOperation", "http://"+r.Host+"/op")
			w.WriteHeader(http.StatusAccepted)
			return
		}
		if strings.HasSuffix(r.URL.Path, "/op") {
			_, _ = w.Write([]byte(`{"status":"Succeeded"}`))
			return
		}
		_, _ = w.Write(readFixture(t, "vm-instance.json"))
	}))
	t.Cleanup(srv.Close)
	cli := client.New(client.StaticCredential{}, client.Options{Endpoint: srv.URL})
	api := New(cli)
	id := "/subscriptions/00000000-0000-0000-0000-000000000011/resourceGroups/app-prod-rg/providers/Microsoft.Compute/virtualMachines/contoso-web-vm"
	require.NoError(t, api.VMPower(context.Background(), id, "start"))
	_, power, err := api.VMInstanceView(context.Background(), id)
	require.NoError(t, err)
	require.Equal(t, "PowerState/running", power)
}

func TestReadOnlyBlocksWrite(t *testing.T) {
	cli := client.New(client.StaticCredential{}, client.Options{Endpoint: "http://127.0.0.1:1", ReadOnly: true})
	_, _, err := cli.PostWrite(context.Background(), "/x")
	require.Error(t, err)
	require.Contains(t, err.Error(), "read-only")
}

func TestAKSKubeconfigDecode(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodPost, r.Method)
		require.Contains(t, r.URL.Path, "listClusterUserCredential")
		require.Equal(t, "exec", r.URL.Query().Get("format"))
		_, _ = w.Write(readFixture(t, "aks-kubeconfig.json"))
	}))
	t.Cleanup(srv.Close)
	cli := client.New(client.StaticCredential{}, client.Options{Endpoint: srv.URL})
	raw, err := New(cli).AKSUserKubeconfig(context.Background(), "/subscriptions/00000000-0000-0000-0000-000000000011/resourceGroups/app-prod-rg/providers/Microsoft.ContainerService/managedClusters/contoso-aks")
	require.NoError(t, err)
	require.Contains(t, string(raw), "kubelogin")
	_, err = base64.StdEncoding.DecodeString("YQ==")
	require.NoError(t, err)
}
