package arg

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestComputeQueriesUseDocumentedPaths(t *testing.T) {
	vm := VMQuery("", "", "")
	require.Contains(t, vm, "properties.extended.instanceView.powerState.code")
	require.Contains(t, vm, "properties.hardwareProfile.vmSize")
	require.Contains(t, vm, "properties.storageProfile.osDisk.osType")
	require.Contains(t, vm, "microsoft.network/networkinterfaces")
	require.Contains(t, vm, "properties.ipAddress")

	require.Contains(t, VMSSQuery("", "", ""), "properties.orchestrationMode")
	require.Contains(t, VMSSUniformInstancesQuery("/subscriptions/x"), "ComputeResources")
	require.Contains(t, VMSSFlexibleInstancesQuery("/subscriptions/x"), "properties.virtualMachineScaleSet.id")
	require.Contains(t, AKSQuery("", "", ""), "properties.agentPoolProfiles")
	require.Contains(t, AKSQuery("", "", ""), "properties.apiServerAccessProfile.enablePrivateCluster")
	require.Contains(t, ACRQuery("", "", ""), "properties.loginServer")
}
