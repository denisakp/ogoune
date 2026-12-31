# ADR NNNN — <Title>

- **Status**: Proposed | Accepted | Superseded by ADR-XXXX | Deprecated
- **Date**: YYYY-MM-DD
- **Deciders**: <names>
- **Scope**: Backend | Frontend | Agent | Whole project
- **Tags**: <storage, scheduler, license, frontend, agent, security, ...>
- **Supersedes**: ADR-XXXX (optional)

## Context

<!--
  Factual description of the situation in Ogoune today.
  What constraints apply (Go 1.25, dual-dialect SQLite+Postgres, single binary
  vs API+worker+Redis, Apache 2.0 throughout (ADR 0014),
  zero-telemetry promise, slice-based solo dev delivery)? What triggered this
  decision? Stay descriptive — no opinion in this section.
-->

## Decision drivers

- Driver 1 (e.g. "must work as a single binary with zero external deps")
- Driver 2 (e.g. "must not break dual-dialect SQLite/Postgres parity")
- Driver 3 (e.g. "must hold the zero-telemetry commitment")

## Options considered

### Option A — short label

Description.

**Pros**
-

**Cons**
-

### Option B — short label

Description.

**Pros**
-

**Cons**
-

### Option C — (if applicable)

...

## Decision

<!--
  The choice, stated affirmatively in the present tense.
  "Ogoune uses sqlc for type-safe queries across SQLite and Postgres."
  NOT "We will use" or "It was decided to use".
-->

## Consequences

### Positive
-

### Negative
-

### Neutral / to watch
-

## Compatibility, migration & rollout

<!--
  Mandatory. Address whichever apply:
  - Dual-dialect impact: does this affect SQLite ↔ Postgres parity (schema, queries, drift checks)?
  - In-flight migration impact: does this collide with GORM→sqlc migration in progress?
  - Spec drift: does any specs/NNN-name/plan.md need updating?
  - Doc drift: CLAUDE.md / AGENTS.md / README.md / docs/business-model.md updates?
  - User-visible: API change, CLI/env change, DB migration, CHANGELOG.md entry needed?
  - Rollout: feature-flagged? gradual slice? hard cutover?
  If none apply, write "No compatibility impact."
-->

## Implementation checklist

- [ ] Concrete step 1 (reference real paths, e.g. `internal/repository/sqlc/queries/`)
- [ ] Concrete step 2 (tests, e.g. `internal/repository/internaltest/ForEachDialect`)
- [ ] Concrete step 3 (docs, e.g. `CLAUDE.md`, `docs/adrs/README.md` index, CHANGELOG)

## References

- Specs: `specs/NNN-name/plan.md`
- Related ADRs: ADR-XXXX
- External: RFCs, upstream docs, CVEs, business docs (`docs/business-model.md`, `.private/STRATEGY.md`)
