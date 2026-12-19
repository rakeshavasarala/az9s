# az9s: a k9s-style terminal UI for Azure

Dec 19, 2026 · @Rakesh A

az9s is a keyboard-driven terminal UI for Azure, built on the same shared core as jf9s. It covers about ten resource types in depth and shows every other resource type read-only through Azure Resource Graph. This document is the build spec for the agent that implements it.

## Summary and goals

**Problem.** Day-to-day Azure work means switching between the portal, `az` one-liners and Resource Graph Explorer, often across several tenants. Questions like “which VMs are stopped but not deallocated?”, “which Key Vault certs expire this month?” or “what changed in this resource group yesterday?” take many clicks.

**Goals for v1.0**

1. One binary, `az9s`, that starts in under 1 second and reuses the user’s existing `az login`, so no new configuration is needed.
2. Works across several Entra tenants, including subscriptions delegated through Azure Lighthouse.
3. The k9s navigation model and keys, shared with jf9s through a common core module (`tui9s`).
4. A generic, read-only view of every Azure resource type, backed by Azure Resource Graph, plus `:arg <KQL>` for ad-hoc queries.
5. Dedicated views for 10 resource areas: VMs and scale sets, AKS, storage, Key Vault, ACR, networking, load balancers and Application Gateway, SQL and open-source databases, Monitor alerts and activity log, and RBAC.
6. Read-only views of Entra ID users, groups, service principals and app registrations.
7. A small, confirmed set of operational writes (start/stop VMs, start/stop AKS, close alerts), all behind one write gate and a `--readonly` switch.

**Non-goals for v1.0**

- App Service and Function Apps.
- Creating, deleting or reconfiguring resources. az9s is not an IaC or provisioning tool.
- Any write to Entra ID.
- Cost Management, Policy, Advisor, Service Bus, Event Hubs, Cosmos DB, Redis and Container Apps get no dedicated views in v1. The generic view still shows them read-only.
- Sovereign clouds (Azure China, Azure Government) are designed for in config but tested only after v1.

**Prior art**

- [az-tui](https://github.com/IAL32/az-tui): k9s-style, but covers Azure Container Apps only.
- [lazyaz](https://karlssonsimon.github.io/lazyaz): lazygit-style explorer for Blob Storage, Service Bus and Key Vault.
- [ak9s](https://pkg.go.dev/github.com/hebo4096/ak9s): k9s-style tool for AKS clusters only.
- [azbrowse](https://github.com/lawrencegripper/azbrowse): a generic ARM tree browser modelled on resources.azure.com.

az9s differs by combining the k9s model, deep views for the core operational resources, a Resource Graph view for everything else, and first-class multi-tenant support.

## Shared core: tui9s (already done)

Before any Azure code, the product-neutral parts of jf9s move into a new module, `github.com/rakeshavasarala/tui9s`. jf9s is then rebased on it with no visible change. az9s starts on the same core, so both tools share keys, skins, dialogs and safety rules.

**What moves to tui9s, and what stays**

| Package in tui9s | Contents | Stays in each tool |
| --- | --- | --- |
| `ui` | Table widget, header, breadcrumbs, command bar, filter prompt, describe/JSON viewer, confirm dialogs, flash area, help screen | Product-specific header fields (via a `HeaderInfo` interface) |
| `app` | Navigation stack, command registry, alias resolution, key dispatch, view lifecycle | The list of registered views |
| `resource` | The `Resource`, `Row`, `Column`, `Action`, `Scope` and `Page` types | Every concrete resource file |
| `dao` | Cache, refresh scheduler, cancellation, background paging | Nothing |
| `safety` | `Mutate` gate, read-only mode, confirm levels, local audit log, the safety lint test (as a reusable `go vet` analyzer) | Which actions mutate |
| `config` | XDG paths, skins, hotkeys, aliases, logging setup, generic context type | Product auth and context loading |
| `testkit` | `tcell.SimulationScreen` helpers, golden-snapshot assertions, fake clock, fixture server | Fixtures |

**Rules for the extraction**

1. `Scope` becomes generic: a map of named levels plus a filter map. jf9s uses `context/project/repo/path`; az9s uses `tenant/subscription/resourceGroup/resource`.
2. tui9s must not import any JFrog or Azure package. A CI check fails if it does.
3. tui9s is versioned with semver tags. Both tools pin a version; Renovate or Dependabot proposes upgrades.
4. Do the extraction as one jf9s pull request that moves code and changes no behaviour. jf9s’s golden snapshots must pass unchanged, which proves it.
5. Skins, hotkeys and aliases use the same file format in both tools, under `~/.config/jf9s/` and `~/.config/az9s/` respectively.

## Tenants, contexts and authentication

In az9s a context is one Entra tenant plus an optional subscription filter, and the scope below it is subscription → resource group → resource. By default az9s signs in with the user’s existing `az login`, the same way jf9s reuses the jf CLI.

**Credentials**

- Default: `azidentity.AzureCLICredential`, one instance per tenant with its `TenantID` set. The user must have run `az login --tenant <id>` for each home tenant they want to use.
- Cross-tenant tokens are refused unless the tenant is listed in `AdditionallyAllowedTenants` ([Azure SDK guidance](https://devblogs.microsoft.com/azure-sdk/guidance-for-multi-tenant-applications-using-the-azure-identity-libraries/)). az9s fills that list from the configured contexts only, never with `*`.
- Other credential types, selected per context: `env` (service principal from `AZURE_*` variables, for CI and demos), `device` (device code, for machines without `az`) and `azd` (Azure Developer CLI).
- Token audiences used: ARM (`https://management.azure.com/.default`), Microsoft Graph (`https://graph.microsoft.com/.default`) and the data planes (Storage, Key Vault, ACR). Each is acquired on first use and cached by azidentity.

**Multi-tenant: two ways to see another tenant**

1. **Direct sign-in.** The user is logged in to each tenant with `az login --tenant`. Every tenant is its own context, with full control-plane and data-plane access, subject to RBAC.
2. **Azure Lighthouse.** Subscriptions delegated from another tenant appear in the managing tenant’s subscription list. ARM calls and Resource Graph queries work on them, because Resource Graph supports Lighthouse ([Microsoft Learn](https://learn.microsoft.com/azure/governance/resource-graph/overview)). Data planes do not: Lighthouse grants no Entra directory roles and no access to Storage blob data or Key Vault secrets ([Microsoft Tech Community](https://techcommunity.microsoft.com/t5/core-infrastructure-and-security/should-you-use-the-new-microsoft-entra-tenant-governance-or/ba-p/4532297)).

What az9s does with this:

- The `:sub` view shows a `HOME TENANT` and a `VIA` column. `VIA` is `direct` or `lighthouse`, taken from the subscription’s `managedByTenants` field.
- For a Lighthouse subscription, data-plane views (blobs, Key Vault items, ACR tags) and Entra views try a direct token for the home tenant first. If the user has no direct login there, the view shows “Lighthouse gives control-plane access only; run `az login --tenant <home tenant>` to see this” instead of an error.
- `:ctx all` runs one Resource Graph query per tenant, each with that tenant’s own token, and merges the results. This works with or without Lighthouse; Lighthouse only means fewer tenants to sign in to. It is meant for cross-tenant searches like “all stopped VMs everywhere”. Resource Graph cannot query more than 1,000 subscriptions in one call, including Lighthouse ones ([Microsoft Learn](https://learn.microsoft.com/en-gb/azure/governance/resource-graph/troubleshoot/general)), so the client batches subscriptions in groups of 1,000 and merges the results.

**Config file** (`~/.config/az9s/config.yaml`)

```yaml
az9s:
  currentContext: contoso-platform
  refreshRate: 30s
  readOnly: false
  cloud: AzureCloud            # AzureCloud | AzureChinaCloud | AzureUSGovernment
  contexts:
    contoso-platform:
      tenantId: 00000000-0000-0000-0000-000000000001
      credential: cli          # cli | env | device | azd
      subscriptions: []        # empty = all visible, including Lighthouse
      defaultResourceGroup: ""
    fabrikam-lab:
      tenantId: 00000000-0000-0000-0000-000000000002
      credential: cli
      subscriptions: ["lab-*"] # names or IDs, globs allowed
      readOnly: true
      proxyURL: http://proxy.example.internal:3128
      caFile: /etc/ssl/certs/corp-ca.pem
aliases:
  vms: vm
  kv: keyvault
```

If the file has no contexts, az9s builds one context per tenant that `az account list` shows, with the CLI’s current subscription selected. Proxy and TLS settings follow the kubeconfig model, exactly as in jf9s, and live in the shared core.

## Architecture

az9s is the jf9s architecture with Azure clients underneath. The shared core does all the UI work; az9s adds resource files and clients for four Azure data sources.

*Diagram: Lists come from Resource Graph; data planes and Entra need a direct login (az9s layers and its four Azure data sources)*

Resource Graph serves every list, ARM serves details and the few writes, and the data planes and Microsoft Graph serve contents and Entra ID. Only the first two work through Lighthouse; the others need a direct login to the resource’s home tenant.

**Repo layout**

```text
az9s/
├── cmd/az9s/main.go
├── internal/
│   ├── auth/            # contexts from config and az CLI, per-tenant azidentity credentials
│   ├── client/
│   │   ├── arg/         # Resource Graph: query, batching, paging, quota headers
│   │   ├── arm/         # ARM details, async operations, activity log, api-version table
│   │   ├── dataplane/   # blob, keyvault, acr
│   │   └── graph/       # Microsoft Graph, GET only
│   ├── model/
│   └── resource/        # one file per view
├── testdata/fixtures/
└── docs/adr/
```

`ui`, `app`, `dao`, `safety` and `config` come from `github.com/rakeshavasarala/tui9s`.

## Resource catalogue

List views read from Azure Resource Graph wherever the data is there, because one query covers every subscription in scope and is far cheaper than walking ARM. ARM is used for children and details that Resource Graph doesn’t index. Data planes are used only where the content lives there: blobs, Key Vault items and ACR tags. Phase numbers refer to the milestones below.

**Navigation and generic views**

| View (aliases) | Columns | Enter goes to | Actions | Source | Phase |
| --- | --- | --- | --- | --- | --- |
| `ctx` | NAME, TENANT ID, CREDENTIAL, SUBS, READONLY, SIGNED IN | switch context | `d` | config + azidentity | 1 |
| `sub` | NAME, ID, HOME TENANT, VIA, STATE | `rg` scoped to it | `d`, `y`, `o` | ARM subscriptions list | 1 |
| `rg` | NAME, SUBSCRIPTION, LOCATION, RESOURCES, TAGS | `res` scoped to it | `d`, `y`, `o`, `a` activity | ARG `resourcecontainers` | 1 |
| `res` | NAME, TYPE, RESOURCE GROUP, SUBSCRIPTION, LOCATION, TAGS | the dedicated view for that type, else `describe` | `d`, `y`, `o`, `u`, `a` | ARG `resources` | 1 |
| `arg` | dynamic, from the query’s `project` | `describe` when the row has an `id` | `:arg <KQL>`, `s` save query | ARG | 1 |
| `activity` (`a`) | TIME, OPERATION, STATUS, CALLER, RESOURCE | `describe` with the full event | time range `1h/24h/7d` | Activity Log API | 1 |

**Dedicated views**

| View (aliases) | Columns | Enter goes to | Actions | Source | Phase |
| --- | --- | --- | --- | --- | --- |
| `vm` | NAME, RG, SIZE, POWER, OS, PRIVATE IP, PUBLIC IP, ZONE | disks and NICs | start, deallocate, restart | ARG (power state from the extended instance view), ARM | 2 |
| `vmss` | NAME, RG, SIZE, CAPACITY, ORCHESTRATION, UPGRADE POLICY | instances (NAME, POWER, LATEST MODEL, ZONE) | none in v1 | ARG, ARM | 2 |
| `aks` | NAME, RG, VERSION, POWER, NODES, POOLS, NETWORK, PRIVATE, UPGRADE | node pools (NAME, MODE, SIZE, COUNT, MIN–MAX, VERSION, OS, ZONES) | start, stop; `s` opens k9s on the cluster | ARG, ARM | 2 |
| `acr` | NAME, RG, SKU, ADMIN USER, PUBLIC ACCESS | repositories → tags (TAG, DIGEST, SIZE, CREATED, UPDATED) | `u` copies the pull reference | ARG, ACR data plane | 2 |
| `storage` (`sa`) | NAME, RG, KIND, SKU, HNS, PUBLIC ACCESS, MIN TLS, NETWORK DEFAULT | containers and file shares → blobs | download a blob to disk | ARG, ARM, Blob data plane | 3 |
| `keyvault` (`kv`) | NAME, RG, SKU, RBAC MODE, SOFT DELETE, PURGE PROTECTION, PUBLIC ACCESS | secrets, certificates, keys (NAME, ENABLED, EXPIRES, UPDATED, TYPE) | reveal one secret value (see safety model) | ARG, Key Vault data plane | 3 |
| `sql`, `pg`, `mysql` | NAME, RG, VERSION, SKU, STATE, HA, STORAGE | databases; firewall rules | start, stop (flexible servers only) | ARG, ARM | 3 |
| `vnet` | NAME, RG, ADDRESS SPACE, SUBNETS, PEERINGS, DNS | subnets (NAME, PREFIX, NSG, ROUTE TABLE, DELEGATION) | none | ARG, ARM | 4 |
| `nsg` | NAME, RG, RULES, ATTACHED TO | rules (PRIORITY, DIRECTION, ACCESS, PROTOCOL, SOURCE, DESTINATION, PORTS); `Ctrl-W` shows default rules | none | ARG | 4 |
| `pip`, `pe` | public IPs: NAME, IP, SKU, ATTACHED TO / private endpoints: NAME, TARGET, GROUP, STATE, IP | the attached resource | none | ARG | 4 |
| `lb`, `agw` | NAME, RG, SKU, FRONTENDS, BACKEND POOLS | backend pools → backend health (App Gateway) | none | ARG, ARM | 4 |
| `alerts` | SEVERITY, STATE, CONDITION, NAME, TARGET, FIRED | `describe` with the alert context | close an alert | ARG `alertsmanagementresources` | 4 |
| `rbac` | PRINCIPAL, TYPE, ROLE, SCOPE, INHERITED | the principal’s Entra view | none | ARG `authorizationresources`, Graph for names | 4 |
| `users` | DISPLAY NAME, UPN, TYPE, ENABLED, CREATED | group memberships | none | Microsoft Graph | 5 |
| `groups` | NAME, TYPE, MEMBERS, DYNAMIC | members | none | Microsoft Graph | 5 |
| `sp`, `apps` | NAME, APP ID, TYPE, NEXT CREDENTIAL EXPIRY | credentials (TYPE, NAME, EXPIRES) | none | Microsoft Graph | 5 |

**Notes for the agent**

- Look up every Resource Graph table and column in the Resource Graph schema browser or Microsoft Learn before using it. Never guess property paths; record real query results as fixtures.
- Use the latest stable `api-version` for each ARM resource provider and keep the versions in one table in `internal/client/arm/versions.go`, so updates are one place.
- Prefer the Azure SDK for Go `armXXX` packages for ARM details and the `azblob`, `azsecrets`/`azcertificates`/`azkeys` and `azcontainerregistry` packages for data planes. Use raw REST only where an SDK is missing or too heavy.
- `s` on an AKS cluster writes a kubeconfig to a temporary file (same as `az aks get-credentials --file`), then starts `k9s --kubeconfig <file>` and returns to az9s when k9s exits. Entra-integrated clusters also need `kubelogin` on `PATH`; check for it and say so if it’s missing.
- `o` opens the resource in the Azure portal, using the tenant-aware portal URL so it works for Lighthouse subscriptions too.

## Keybindings and commands

az9s inherits every global key from tui9s, so jf9s users already know `:`, `/`, `Enter`, `Esc`, `?`, `d`, `y`, `e`, `o`, `u`, sorting with `Shift-<letter>` and `Ctrl-D`/`Ctrl-R`. Only the keys below are specific to az9s.

| Key or command | Action |
| --- | --- |
| `:sub <name>` | Pin a subscription; `:sub all` clears it |
| `:rg <name>` | Pin a resource group, like a k9s namespace; `:rg all` clears it |
| `0`–`9` | Favourite subscription or resource-group scopes, set in config |
| `:arg <KQL>` | Run a Resource Graph query in the current scope |
| `:res <type>` | Generic view filtered to one type, e.g. `:res microsoft.cache/redis` |
| `:ctx all` | All contexts at once, for cross-tenant searches |
| `a` | Activity log for the selected row’s scope |
| `/-t key=value` | Filter by tag (server-side for Resource Graph views) |
| `s` | On AKS: open k9s on that cluster |
| `Ctrl-P` | Power menu: start, stop or deallocate, restart (VMs, AKS, flexible servers), always confirmed. Not single capital letters, because Shift-\<letter> already sorts columns |
| `Ctrl-V` | Reveal a Key Vault secret value (type-to-confirm, auto-hides) |

The header shows the context, the pinned subscription and resource group, the signed-in user’s UPN, and a `LH` badge when the current subscription comes through Lighthouse.

**Command line**

```text
az9s                             # current az CLI tenant and subscription
az9s --context fabrikam-lab
az9s --readonly
az9s -c vm --rg app-prod-rg      # start in a view and scope
az9s info                        # config paths, contexts, credential status
```

## Safety model

az9s reuses the tui9s safety gate unchanged: one `Mutate` path, read-only mode, confirm dialogs and a local audit log. What is Azure-specific is the short list of writes and the handling of secrets.

**The complete list of writes in v1**

| Action | Views | Confirm level |
| --- | --- | --- |
| Start | VM, AKS, PostgreSQL/MySQL flexible | Yes/No |
| Stop or deallocate | VM (deallocate is the default; plain stop is offered with a warning that it keeps billing), AKS, flexible servers | Type the resource name |
| Restart | VM | Type the resource name |
| Close alert | alerts | Yes/No |

Anything else is read-only. Adding a write means changing this table in the spec first. Entra ID views have no write actions at all, and the Microsoft Graph client is built without any non-GET method, which a unit test enforces.

**Bulk actions.** Marking rows with `Space` works for the actions above. The dialog lists every target with its subscription and tenant, and always requires typing the count (for example `3`).

**Long-running operations.** Start, stop and restart return an Azure async operation. The row shows `Starting…` or `Stopping…` and polls the operation URL until it finishes. The user can leave the view; completion appears in the flash area.

**Secrets and data**

- Key Vault lists names and metadata only. A secret value is fetched only on `Ctrl-V` after typing the secret name, shown in a dialog for 30 s, and never written to the log, the JSON view or crash output. `c` in that dialog copies it to the clipboard through OSC 52 and clears the clipboard after 30 s where the terminal allows.
- Storage uses Entra tokens only. az9s never calls `listKeys`, never shows account keys and never generates SAS tokens. If the user lacks a data role such as Storage Blob Data Reader, the view says so.
- ACR uses Entra tokens for the registry data plane, never the admin user’s password.
- Tokens are never logged. Only the UPN, tenant and expiry are shown or logged.

**Permissions.** Like jf9s, az9s lets Azure decide. 401 and 403 become clear messages in the view that name the missing role where Azure’s error says it. Lighthouse subscriptions get the data-plane message described in the authentication section.

## Performance, throttling and caching

Azure throttles harder than JFrog, so az9s budgets its requests. The performance targets from jf9s still apply: first view in under 1 s, key presses in under 50 ms on cached data, and no frozen UI.

**Resource Graph first.** One Resource Graph query replaces a call per subscription and resource group. List views run a single query for the whole scope, page with the skip token, and stop at a cap (default 50,000 rows), exactly like jf9s’s background paging.

**Throttling**

- Read the remaining-quota headers on every response: `x-ms-ratelimit-remaining-*` on ARM and `x-ms-user-quota-remaining` / `x-ms-user-quota-resets-after` on Resource Graph. When quota drops below 20%, slow background refresh down and show a `THROTTLE` badge.
- On 429, wait for `Retry-After`, then retry idempotent reads up to 3 times. Never retry writes automatically.
- Only the visible view refreshes. The default refresh is 30 s for Resource Graph views and 60 s for views that fan out to ARM or a data plane.

**Freshness.** Resource Graph is eventually consistent: it indexes changes with a short delay ([Microsoft Learn](https://docs.azure.cn/en-us/governance/resource-graph/overview)). After a write, az9s refreshes the affected row from ARM directly instead of waiting for Resource Graph, and marks it `↻ ARM` until the next Resource Graph refresh agrees.

**Caching.** Subscription and tenant lists are cached for 10 minutes, Entra principal names (for RBAC rows) for 1 hour, and everything else for the view’s refresh interval. Switching context clears all caches.

**Expensive calls on demand only.** Metrics, App Gateway backend health and activity log queries over 7 days run only when the user asks (`Ctrl-R` or opening the view), never on a timer.

## Testing strategy

The same rules as jf9s apply: CI never touches a real Azure tenant, and the shared `tui9s/testkit` provides the screen simulator, golden snapshots, fake clock and fixture server.

| Layer | What to test | How |
| --- | --- | --- |
| `auth` | Context building from `az account list`, per-tenant credentials, allowed-tenant list, Lighthouse detection | Fake `az` binary on `PATH`; fake token credential |
| `client/arg` | Query building, scope batching over 1,000 subscriptions, skip-token paging, quota headers, 429 handling | `httptest` server with recorded responses |
| `client/arm`, data planes, Graph | Request shape, async operation polling, error-to-message mapping, the Graph “GET only” rule | `httptest`; the Azure SDK’s `fake` server packages where a provider has them |
| `resource/*` | Columns, sort keys, actions per scope and role, Lighthouse data-plane message | Pure Go tests with a fake `dao` |
| `ui` | Scope pinning, power menu, secret reveal dialog hides after 30 s | `testkit` golden snapshots |
| Safety | Only the four writes exist; read-only blocks them; secrets never reach logs | Unit tests, the shared safety analyzer, and a log-scan test that greps test logs for fixture secret values |
| Contract (optional) | Fixtures still match Azure | `make contract AZ9S_CONTRACT_CONTEXT=<name>` against a personal sandbox subscription, never a work tenant |

Fixtures must use only fictional names (`contoso`, `fabrikam`, `example.internal`) and GUIDs of the form 00000000-0000-0000-0000-0000000000NN. A CI check fails if a fixture contains any GUID that doesn’t match that pattern, so real tenant or subscription IDs can’t slip into the public repo.

## Milestones and acceptance criteria

There are six milestones. M0 happens in the jf9s repo; M1 to M5 build az9s, and each ends in a release someone can use daily. The read-only views come first, and the few writes arrive with the compute views in M2.

*Diagram: Six milestones: shared core first, Entra ID and release last (delivery plan · M0 in jf9s, M1–M5 in az9s)*

**M0 Shared core (tui9s v0.1.0)**

- [ ] tui9s repo created with the packages from the shared-core section, Apache-2.0, CI on GitHub Actions
- [ ] jf9s depends on tui9s, and every jf9s golden snapshot passes unchanged
- [ ] tui9s imports no JFrog or Azure package (CI check)
- [ ] Safety analyzer published as a reusable `go vet` analyzer

**M1 Navigate (v0.1)**

- [ ] Contexts built from config and from `az account list`; `:ctx` switches tenants; `:ctx all` works
- [ ] `sub` shows home tenant and Lighthouse status; `rg` and `res` work across all subscriptions in scope
- [ ] `:arg <KQL>` runs queries with batching over 1,000 subscriptions and skip-token paging
- [ ] `a` shows the activity log for any subscription, resource group or resource
- [ ] `o` opens the portal at the right tenant, including for Lighthouse subscriptions

**M2 Compute (v0.2)**

- [ ] `vm`, `vmss`, `aks` and `acr` views with their drill-downs
- [ ] Power menu (`Ctrl-P`) for VMs and AKS with confirmations, async progress and ARM row refresh
- [ ] `s` on an AKS cluster opens k9s and returns to az9s afterwards; missing `kubelogin` is explained

**M3 Data (v0.3)**

- [ ] `storage` with containers, file shares and blob browsing using Entra tokens only
- [ ] `kv` with secrets, certs and keys, expiry colouring (expired red, under 30 days yellow) and the guarded reveal
- [ ] `sql`, `pg` and `mysql` views; start/stop for flexible servers
- [ ] Lighthouse subscriptions show the data-plane message instead of errors

**M4 Network and operations (v0.4)**

- [ ] `vnet`, `nsg` (with default rules toggle), `pip`, `pe`, `lb` and `agw` with backend health
- [ ] `alerts` with close, and `rbac` with principal names resolved through Microsoft Graph
- [ ] Throttling badge and adaptive refresh verified against a sandbox with forced 429s

**M5 Entra ID and release (v1.0)**

- [ ] `users`, `groups`, `sp` and `apps` views, read-only, with credential expiry colouring
- [ ] Graph client proven GET-only by test
- [ ] Performance targets met; GoReleaser builds, Homebrew tap and README with a GIF
- [ ] Contract tests re-run against the sandbox tenants with no diffs

## Instructions for the implementing agent

The working rules from the jf9s spec apply unchanged: ADR first, then client with fixtures and tests, then resources, then UI; one pull request per milestone with a demo recording; README and CHANGELOG updated each time. Stop and ask the owner only when Azure behaves differently from this spec or a decision below doesn’t cover a case.

**Azure-specific rules**

1. Start with M0 in the jf9s repo. Don’t create the az9s repo until tui9s v0.1.0 is tagged and jf9s builds against it.
2. Before using any Resource Graph table, ARM property or Graph field, look it up on Microsoft Learn or in the Resource Graph schema browser and save a real response as a fixture, scrubbed to fictional names and fake GUIDs.
3. Use the Azure SDK for Go for credentials, ARM and data planes. Use `azcore` pipelines with az9s’s own retry and logging policies so throttling and redaction behave the same everywhere.
4. Keep the list of writes exactly as in the safety model. A pull request that adds a write must update the spec first.
5. Develop against a personal sandbox subscription. Use a second sandbox tenant to test multi-tenant, and a Lighthouse delegation between the two to test Lighthouse.

**Definition of done for each milestone**

- [ ] All views listed for the milestone work against fixtures and the sandbox
- [ ] `go test -race ./...`, `golangci-lint`, the safety analyzer and the fixture GUID check pass
- [ ] Read-only mode, 403 handling and the Lighthouse data-plane message checked by hand in every new view
- [ ] Help screen and key hints generated for every new view
- [ ] README, CHANGELOG and ADRs updated; demo recording on the pull request

**Decisions**

- Repos: `github.com/rakeshavasarala/tui9s` (shared core) and `github.com/rakeshavasarala/az9s`, both Apache-2.0, CI on GitHub Actions, releases with GoReleaser. Only fictional names (`contoso`, `fabrikam`, `example.internal`) in code, docs and fixtures.
- Shared code is extracted from jf9s into tui9s first (M0).
- Multi-tenant from v1: one context per tenant via `az login --tenant`, plus Lighthouse-delegated subscriptions.
- App Service and Function Apps are out of scope.
- Entra ID is included, read-only: users, groups, service principals and app registrations.
- Writes are limited to start, stop/deallocate and restart (VMs, AKS, flexible servers) and closing alerts.
- No minimum `az` CLI version. az9s checks `az version` at startup and logs it; if `az` is missing, it falls back to the other credential types.
