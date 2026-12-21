# az9s

A k9s-style terminal UI for Azure.

## Install

```bash
go install github.com/rakeshavasarala/az9s/cmd/az9s@latest
```

## First run

az9s reuses the Azure CLI login. If you have already run `az login`, start:

```bash
az9s
```

For another tenant:

```bash
az login --tenant <tenant-id>
az9s --context <context>
```

Read-only mode hides every write:

```bash
az9s --readonly
```

Start in a view and pin a resource group:

```bash
az9s -c res --rg app-prod-rg
```

Print config paths, contexts and credential status:

```bash
az9s info
```

## Keys

| Key | Action |
| --- | --- |
| `:` | Command bar (`:ctx`, `:sub`, `:rg`, `:res`, `:vm`, `:vmss`, `:aks`, `:acr`, `:arg`, `:activity`) |
| `/` | Filter rows; `/env=prod` matches the TAGS column |
| `Enter` / `Esc` | Drill down / back |
| `d` / `y` / `e` | Describe / raw JSON / `$EDITOR` |
| `o` | Open the Azure portal at the right tenant |
| `u` | Copy the portal URL |
| `a` | Activity log for the selected row |
| `s` | On AKS, open k9s; on `:arg`, save the query |
| `Ctrl-P` | Power menu for VMs and AKS |
| `?` | Help |
| `Ctrl-R` | Refresh |
| `Ctrl-W` | Wide columns |
| `Ctrl-Q` | Quit |

`:sub <name>` pins a subscription. `:rg <name>` pins a resource group. `:ctx all` searches every signed-in tenant.

VM deallocate is the default power action. Plain stop is offered with a warning that it keeps billing. Start asks Yes/No; stop, deallocate and restart require typing the resource name.

## Plugins

az9s ships no default plugins. Add your own in `~/.config/az9s/plugins.yaml`. `:plugins` lists what loaded; `:runs` lists recent runs.

SSH to a VM through Azure Bastion:

```yaml
plugins:
  bastion-ssh:
    shortCut: Alt-s
    description: SSH via Bastion
    scopes: [vm]
    command: az
    args: [network, bastion, ssh, --name, hub-bastion, --resource-group, hub-rg,
           --target-resource-id, "$RESOURCE_ID", --auth-type, AAD,
           --subscription, "$SUBSCRIPTION_ID"]
    readOnly: true
```

Restart deployments on an AKS cluster:

```yaml
plugins:
  aks-rollout-restart:
    shortCut: Ctrl-t
    description: Restart all deployments in the default namespace
    scopes: [aks]
    workdir: true
    steps:
      - command: az
        args: [aks, get-credentials, -n, "$NAME", -g, "$RESOURCE_GROUP",
               --subscription, "$SUBSCRIPTION_ID", --file, "$WORKDIR/kubeconfig"]
      - command: kubectl
        args: [--kubeconfig, "$WORKDIR/kubeconfig", -n, default, rollout, restart, deployment]
```

Pass `--subscription "$SUBSCRIPTION_ID"` yourself. Plugins never change the `az` default subscription.

## Config


`~/.config/az9s/config.yaml` follows the spec: one context per tenant, optional subscription globs, `cli` / `env` / `device` / `azd` credentials.

## License

Apache-2.0
