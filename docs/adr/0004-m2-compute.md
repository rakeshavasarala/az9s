# ADR-0004: Compute views, power writes, and AKS kubeconfig

## Status

Accepted

## Context

M2 adds VM, VMSS, AKS and ACR views. The only writes in this milestone are VM start/deallocate/stop/restart and AKS start/stop. ACR content lives on the registry data plane and needs an Entra token for the registry's home tenant. Lighthouse does not grant that token.

## Decision

- List VMs, scale sets, clusters and registries from Resource Graph, using documented property paths (`properties.extended.instanceView.powerState.code`, `properties.hardwareProfile.vmSize`, `sku.capacity`, `properties.powerState.code`, `sku.name`).
- VM private and public IPs come from the documented NIC and public-IP joins.
- Uniform VMSS instances are read from the `ComputeResources` table; flexible instances from `Resources` where `properties.virtualMachineScaleSet.id` is set. ARM list with `$expand=instanceView` is the fallback.
- Power actions POST to the Compute (`2026-04-01`) or AKS (`2026-05-01`) start/stop/deallocate/restart endpoints, then poll `Azure-AsyncOperation` or `Location`. Writes are never retried.
- After a write, the row is refreshed from ARM (`$expand=instanceView` or cluster GET) and marked `↻ ARM`.
- ACR uses `https://containerregistry.azure.net/.default` and `/acr/v1/_catalog` plus `/acr/v1/{name}/_tags`. Admin passwords are never requested.
- `s` on AKS calls `listClusterUserCredential` with `format=exec`, writes a temp kubeconfig, and runs `k9s --kubeconfig`. Missing `kubelogin` is reported before launch.

## Consequences

- Read-only mode hides every power action.
- Lighthouse ACR views show the control-plane-only message when no direct home-tenant login exists.
