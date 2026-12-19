# ADR-0003: Resource Graph first, ARM for the rest of M1

## Status

Accepted

## Context

List views should run one Resource Graph query for the whole scope. Subscription metadata, including Lighthouse `managedByTenants`, comes from the ARM subscriptions list. Activity log is not in Resource Graph. Azure throttles harder than JFrog, so quota headers and 429 handling must be uniform.

## Decision

- Credentials come from the Azure SDK (`azidentity` / `azcore.TokenCredential`).
- M1 talks to Azure with a thin HTTP client on that credential so Resource Graph quota headers, ARM remaining-quota headers, skip-token paging, 1,000-subscription batching and `Retry-After` stay in one pipeline.
- Resource Graph uses `POST /providers/Microsoft.ResourceGraph/resources?api-version=2024-04-01` with `resultFormat=objectArray`.
- Subscriptions use `GET /subscriptions?api-version=2022-12-01`.
- Activity log uses `GET /subscriptions/{id}/providers/Microsoft.Insights/eventtypes/management/values?api-version=2015-04-01`.
- API versions live in `internal/client/arm/versions.go`.
- Reads retry 429 up to 3 times. Writes are not retried. M1 has no writes.
- Fixtures follow Microsoft Learn sample shapes, scrubbed to `contoso` / `fabrikam` names and GUIDs of the form `00000000-0000-0000-0000-0000000000NN`.

## Consequences

- CI never contacts a real tenant.
- Dedicated ARM detail calls in later milestones can move onto `armXXX` SDK clients that share the same credential and retry policy.
