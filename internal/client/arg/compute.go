package arg

import (
	"fmt"
	"strings"
)

func VMQuery(subscription, resourceGroup, tag string) string {
	var b strings.Builder
	b.WriteString("resources | where type =~ 'microsoft.compute/virtualmachines'")
	writeScopeFilters(&b, subscription, resourceGroup, tag)
	b.WriteString(" | extend nics=array_length(properties.networkProfile.networkInterfaces)")
	b.WriteString(" | mv-expand nic=properties.networkProfile.networkInterfaces")
	b.WriteString(" | where nics == 1 or nic.properties.primary =~ 'true' or isempty(nic)")
	b.WriteString(" | project id, name, resourceGroup, subscriptionId, location, tags, zones,")
	b.WriteString(" vmSize=tostring(properties.hardwareProfile.vmSize),")
	b.WriteString(" powerState=tostring(properties.extended.instanceView.powerState.code),")
	b.WriteString(" osType=tostring(properties.storageProfile.osDisk.osType),")
	b.WriteString(" nicId=tostring(nic.id)")
	b.WriteString(" | join kind=leftouter (resources | where type =~ 'microsoft.network/networkinterfaces'")
	b.WriteString(" | extend ipConfigsCount=array_length(properties.ipConfigurations)")
	b.WriteString(" | mv-expand ipconfig=properties.ipConfigurations")
	b.WriteString(" | where ipConfigsCount == 1 or ipconfig.properties.primary =~ 'true'")
	b.WriteString(" | project nicId=id, privateIP=tostring(ipconfig.properties.privateIPAddress), publicIpId=tostring(ipconfig.properties.publicIPAddress.id)) on nicId")
	b.WriteString(" | join kind=leftouter (resources | where type =~ 'microsoft.network/publicipaddresses'")
	b.WriteString(" | project publicIpId=id, publicIpAddress=tostring(properties.ipAddress)) on publicIpId")
	b.WriteString(" | project id, name, resourceGroup, subscriptionId, location, tags, zones, vmSize, powerState, osType, privateIP, publicIpAddress, nicId")
	return b.String()
}

func VMChildrenQuery(id string) string {
	return fmt.Sprintf("resources | where id =~ '%s' | project id, name, resourceGroup, subscriptionId, osDisk=properties.storageProfile.osDisk, dataDisks=properties.storageProfile.dataDisks, nics=properties.networkProfile.networkInterfaces", escape(id))
}

func VMSSQuery(subscription, resourceGroup, tag string) string {
	var b strings.Builder
	b.WriteString("resources | where type =~ 'microsoft.compute/virtualmachinescalesets'")
	writeScopeFilters(&b, subscription, resourceGroup, tag)
	b.WriteString(" | project id, name, resourceGroup, subscriptionId, location, tags,")
	b.WriteString(" size=tostring(sku.name), capacity=toint(sku.capacity),")
	b.WriteString(" orchestration=tostring(properties.orchestrationMode),")
	b.WriteString(" upgradePolicy=tostring(properties.upgradePolicy.mode)")
	return b.String()
}

func VMSSUniformInstancesQuery(vmssID string) string {
	return fmt.Sprintf("ComputeResources | where type =~ 'microsoft.compute/virtualmachinescalesets/virtualmachines' | where id startswith '%s/' | extend powerState=tostring(properties.extended.instanceView.powerState.code), latestModel=tostring(properties.latestModelApplied) | project id, name, resourceGroup, subscriptionId, zones, powerState, latestModel", escape(vmssID))
}

func VMSSFlexibleInstancesQuery(vmssID string) string {
	return fmt.Sprintf("resources | where type =~ 'microsoft.compute/virtualmachines' | extend vmss=tostring(properties.virtualMachineScaleSet.id) | where vmss =~ '%s' | extend powerState=tostring(properties.extended.instanceView.powerState.code), latestModel=tostring(properties.latestModelApplied) | project id, name, resourceGroup, subscriptionId, zones, powerState, latestModel", escape(vmssID))
}

func AKSQuery(subscription, resourceGroup, tag string) string {
	var b strings.Builder
	b.WriteString("resources | where type =~ 'microsoft.containerservice/managedclusters'")
	writeScopeFilters(&b, subscription, resourceGroup, tag)
	b.WriteString(" | project id, name, resourceGroup, subscriptionId, location, tags,")
	b.WriteString(" version=tostring(properties.kubernetesVersion),")
	b.WriteString(" powerState=tostring(properties.powerState.code),")
	b.WriteString(" pools=properties.agentPoolProfiles,")
	b.WriteString(" network=tostring(properties.networkProfile.networkPlugin),")
	b.WriteString(" private=tostring(properties.apiServerAccessProfile.enablePrivateCluster),")
	b.WriteString(" upgrade=tostring(properties.autoUpgradeProfile.upgradeChannel),")
	b.WriteString(" aadProfile=properties.aadProfile")
	return b.String()
}

func ACRQuery(subscription, resourceGroup, tag string) string {
	var b strings.Builder
	b.WriteString("resources | where type =~ 'microsoft.containerregistry/registries'")
	writeScopeFilters(&b, subscription, resourceGroup, tag)
	b.WriteString(" | project id, name, resourceGroup, subscriptionId, location, tags,")
	b.WriteString(" sku=tostring(sku.name),")
	b.WriteString(" adminUser=tostring(properties.adminUserEnabled),")
	b.WriteString(" publicAccess=tostring(properties.publicNetworkAccess),")
	b.WriteString(" loginServer=tostring(properties.loginServer)")
	return b.String()
}

func writeScopeFilters(b *strings.Builder, subscription, resourceGroup, tag string) {
	if subscription != "" {
		fmt.Fprintf(b, " | where subscriptionId =~ '%s'", escape(subscription))
	}
	if resourceGroup != "" {
		fmt.Fprintf(b, " | where resourceGroup =~ '%s'", escape(resourceGroup))
	}
	if key, val, ok := splitTag(tag); ok {
		fmt.Fprintf(b, " | where tags['%s'] =~ '%s'", escape(key), escape(val))
	}
}
