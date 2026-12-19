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

## Config

`~/.config/az9s/config.yaml` follows the spec: one context per tenant, optional subscription globs, `cli` / `env` / `device` / `azd` credentials.

## License

Apache-2.0
