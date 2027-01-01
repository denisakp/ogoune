# ADR 0014 — Ogoune is fully open source: no Enterprise Edition, no hosted offer

- **Status**: Accepted
- **Date**: 2026-12-31
- **Deciders**: @denisakp
- **Scope**: Whole project
- **Tags**: license, business, governance
- **Supersedes**: ADR-0001, ADR-0006

## Context

ADR-0001 put the core under Apache 2.0 and reserved `internal/ee/` for a commercial, source-available Enterprise Edition. ADR-0006 added a prefix check on `ENTERPRISE_LICENSE_KEY` to tell the two apart at runtime.

What exists today:

- `internal/ee/` holds one package of about 35 lines. It contains no feature.
- The key gates one visible behaviour: whether the public status page shows "Powered by Ogoune".
- The UI advertises Enterprise options (shared dashboards, custom reports) that were never built.
- The public docs describe an Enterprise Edition and a managed Cloud that do not exist.
- Contributors must sign a CLA whose purpose is to allow commercial relicensing.

The maintainer has decided not to pursue a commercial or hosted offer, and to keep developing and maintaining Ogoune as an open-source project.

## Decision drivers

- One licence that a reader understands in one line.
- No promise in the product or the docs that nobody is working on.
- Attribution when the code is reused.
- Nothing to migrate for existing installs and API clients.

## Options considered

### Option A — Apache 2.0 for everything

**Pros**
- Already the licence of the whole core; no change for users or redistributors.
- Section 4 requires redistributors to keep the copyright notices and the `NOTICE` content.
- Section 5 covers contributions, so no CLA is needed.

**Cons**
- Attribution is only required on redistribution. Someone running a modified copy as a service owes no visible credit.

### Option B — A licence that requires visible attribution (for example CPAL)

**Pros**
- Credit must appear in the user interface.

**Cons**
- Uncommon, often refused by legal teams, and a new obligation for people already using the project under Apache 2.0.

### Option C — No licence

**Cons**
- Without a licence all rights are reserved: nobody could legally use, modify or redistribute the code. This is the opposite of the goal.

### Option D — Keep the open-core structure, unused

**Pros**
- No work now.

**Cons**
- The docs, the UI and the CLA keep describing an offer that will not exist.

## Decision

**Every file in Ogoune is under Apache 2.0. There is no Enterprise Edition, no licence key and no hosted offer.** Attribution travels through `LICENSE` and `NOTICE`; a visible credit is requested, not required. Contributions are accepted under Apache 2.0 (inbound = outbound), without a CLA.

## Consequences

### Positive
- One licence, one edition, one set of docs.
- Lower barrier for contributors.
- Less code and fewer UI states.

### Negative
- Without a CLA, relicensing later would need the agreement of every outside contributor.
- No revenue is planned to fund maintenance; it stays best-effort.

### Neutral / to watch
- "Powered by Ogoune" is always shown on the public status page. There is no setting to hide it; Apache 2.0 allows a fork to remove it.
- Ideas once tagged Enterprise (roles, SSO, audit log) are unscheduled ideas on the roadmap.
- PostgreSQL and Redis support was always in the Apache 2.0 core and is unaffected.
- ADR-0013 (single-tenant) stays valid. Its remarks about a hosted offer no longer apply.
- ADR-0007 (zero telemetry) stays valid and now covers the whole product.

## Compatibility, migration & rollout

- **API**: `edition` stays in the responses that had it and is always `community`; `powered_by_required` is always `true`. No change to the v1 contract.
- **Environment**: `ENTERPRISE_LICENSE_KEY` is ignored. An install that set a `pg_ent_` key shows the attribution again.
- **Database**: no migration.
- **Past releases**: tags up to `v1.0.0-beta.12` keep the licence files they shipped with.

## Implementation checklist

- [x] Remove `internal/ee/`, `LICENSE.ee`, `cla.md` and `ENTERPRISE_LICENSE_KEY`.
- [x] Remove the Enterprise affordances from the UI.
- [x] `scripts/license/check-spdx.sh` fails if the EE licence or package comes back.
- [x] Update README, CONTRIBUTING, roadmap, trademark policy, public docs and the ADR index.

## References

- Related ADRs: ADR-0001 and ADR-0006 (superseded), ADR-0007, ADR-0013.
- [How Ogoune is run](../business-model.md), [Apache License 2.0](https://www.apache.org/licenses/LICENSE-2.0).
