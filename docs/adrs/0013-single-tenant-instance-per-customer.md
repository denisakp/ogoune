# ADR 0013 — Ogoune stays single-tenant; hosted offers isolate customers by instance

> **Note 2026-12-31**: still in force. [ADR-0014](./0014-fully-open-source.md) drops the hosted offer, so only the single-tenant part of this decision applies; the parts about hosted customers are moot.

- **Status**: Accepted
- **Date**: 2026-12-08 (accepted 2026-12-10)
- **Deciders**: @denisakp
- **Scope**: Both (the data model is shared; the hosted offer is EE)
- **Tags**: architecture, tenancy, storage, security, business

## Context

Ogoune's data model is **single-tenant**. One deployment holds one pool of monitors, hosts, incidents, notification channels, status pages, users and API keys. There is no `tenant_id` (or `org_id`) on any table, no tenant-scoped authentication, and no query is filtered by one. ADRs 0001 to 0012 say nothing on the subject.

The question has been open since the agent-monitoring triage (`.private/active/decisions/multi-tenancy.md`): should several organisations share one instance? It matters now because:

- The product strategy lists an **EE Cloud** (hosted, managed) as an additional service, with a private beta first and a public signup later, and an MSP-style customer would want several clients under one roof.
- Host and agent monitoring (specs 080 to 093) and multi-location probes (spec 099) add more per-customer data and more credentials stored by the instance: the cost of getting isolation wrong has gone up.
- Several recent features assume **one instance, one operator**: the erasure fingerprint key (spec 097), the single `APP_SECRET_KEY` or Vault key, the oldest-SMTP-channel convention for operator mail, the global `ALLOW_PRIVATE_TARGETS` policy, retention settings, and the `location` and `host` feed categories.

Two axes are easy to confuse and are separate here: *agents and probes* are monitoring depth inside one account; *multi-tenancy* is isolation between distinct organisations.

Constraints that apply: dual-dialect SQLite and Postgres parity (ADR 0002), the Community single binary with no required infrastructure, sqlc-only repositories (ADR 0003), a solo developer, and the zero-telemetry Community promise (ADR 0007).

## Decision drivers

- A hosted offer must never leak one customer's data, credentials or probe results to another.
- Community must stay a single binary with no tenant concepts a self-hoster has to understand.
- The change must be reversible in cost: a tenancy model spread across every query is not.
- Bootstrap, solo-developer delivery: operating cost and implementation cost both count.
- The first hosted customers are few (private beta); breadth of isolation matters less than its strength.

## Options considered

### Option A — Stay single-tenant; one instance per customer

Each customer of the hosted offer gets their own deployment (own database, own key, own domain). Nothing in the schema changes.

**Pros**
- Strongest isolation available: separate database and separate encryption key per customer. A missing `WHERE tenant_id = ?` cannot exist.
- No change to the data model, to sqlc queries, or to the Community build.
- Every feature shipped so far (Vault key, erasure, probes, escalation) keeps its meaning unchanged.
- Fits a private beta of tens of customers.

**Cons**
- Operating cost grows per customer (provisioning, upgrades, backups, monitoring of the fleet). Needs automation before it scales.
- An MSP wanting one console over many clients is not served.
- Resource overhead per tenant is higher than shared rows.

### Option B — Row-level tenancy (`tenant_id` everywhere, shared instance)

Add a tenant column to every table, scope every repository query and every authenticated request, add tenant-scoped users and keys.

**Pros**
- Cheapest to run at large customer counts; a single console for MSPs.

**Cons**
- Touches every table, every sqlc query in both dialects, every handler, every worker, and the scheduler. The largest regression surface the codebase could take on.
- Isolation is only as good as the discipline of every future query; one omission is a cross-customer leak.
- Shared encryption key by default; per-tenant keys are a further project.
- Every feature with a global setting (private targets, SMTP fallback, retention) needs a per-tenant answer.
- Pushes tenant concepts into the Community build or forces a build split.

### Option C — Database or schema per tenant on a shared application

One application process serves many tenants, each with their own database or schema, chosen per request.

**Pros**
- Strong data isolation without a `tenant_id` on every row.

**Cons**
- Needs a connection router, per-tenant migrations at upgrade time, and per-tenant schedulers and workers; most of the operational weight of Option A plus most of the code weight of Option B.
- Dual-dialect parity doubles the work (schemas on Postgres, files on SQLite).

## Decision

**Ogoune is single-tenant. A hosted offer isolates customers by running one instance per customer.** No tenant identifier is added to the data model, and no tenant concept appears in Community.

This is reviewed when one of these becomes true, not before: paying customers need several isolated organisations under one login (the MSP case) and cannot be served by several instances; or the per-instance operating cost of the hosted offer, measured on real customers, exceeds what automation can absorb. If either happens, a new ADR proposes Option B or C against the data then available, and supersedes this one.

## Consequences

### Positive
- No schema, query, API or Community change; nothing to regress.
- Isolation is physical: separate database, separate key, separate probes and credentials.
- Features keep their single-operator assumptions without a per-tenant retrofit.

### Negative
- The hosted offer needs provisioning automation (create, upgrade, back up, remove an instance) that does not exist yet and is not part of this ADR.
- No MSP console; those customers get several instances or wait.
- Per-customer idle cost is higher than a shared model.

### Neutral / to watch
- Keep new features free of assumptions that would block a later move: no new process-wide singletons holding customer data, and settings that already live in the database stay there.
- Spec 099 locations and probe credentials are per instance; a probe belongs to exactly one instance.

## Compatibility, migration & rollout

No compatibility impact. No migration, API, environment or Community behaviour changes. This ADR records a decision not to change the model.

## Implementation checklist

- [x] Add the index row to `docs/adrs/README.md`.
- [x] Link this ADR from the multi-tenancy entry in the private decisions notes (`.private/active/decisions/multi-tenancy.md`, edited in place, not committed).
- [ ] When the hosted offer is scheduled, write its provisioning plan as a spec (`specs/NNN-hosted-provisioning/`), separate from this decision.

## References

- Related ADRs: ADR-0001 (open-core), ADR-0002 (dual-dialect), ADR-0003 (sqlc), ADR-0007 (zero telemetry), ADR-0009 (credential encryption).
- Specs: `specs/097-vault-key-provider/` (single instance key), `specs/099-multi-location-checks/` (probes belong to one instance).
- Business: `.private/STRATEGY.md` (EE Cloud phases), `.private/active/decisions/multi-tenancy.md`, `.private/active/decisions/free-paid-tiering.md`.
