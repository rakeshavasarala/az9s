# Changelog

## Unreleased

- Adopt tui9s v0.2.0 plugins, with variables for the current views and README examples

## 0.2.0

- VM, scale set, AKS and ACR views with drill-downs
- Ctrl-P power menu for VMs and AKS, with confirmations, async polling and ARM row refresh
- `s` on an AKS cluster opens k9s and returns to az9s; missing `kubelogin` is explained
- ACR repositories and tags via Entra tokens; Lighthouse registries show the home-tenant login message

## 0.1.0

- Navigate contexts, subscriptions, resource groups and generic resources
- Resource Graph queries with skip-token paging and 1,000-subscription batching
- Activity log for a subscription, resource group or resource
- Tenant-aware portal links, including Lighthouse subscriptions
- Multi-tenant contexts from config or `az account list`
