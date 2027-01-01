# Roadmap

This document is public and intentionally transparent. It shows what we have built, what we are working on, and where 
we are going.

> **Last updated:** January 2027 — v1.0.0-beta.13
> **How the project is run:** see [`GOVERNANCE.md`](../GOVERNANCE.md).

---

## Our model

Ogoune is **fully open source** under the [Apache License 2.0](../LICENSE). There is one edition, no licence key, and no hosted offer ([ADR 0014](./adrs/0014-fully-open-source.md)). Everything on this page ships to everyone, or does not ship.

It is maintained on a best-effort basis. Unticked items are intentions, not commitments.

**Prior licensing.** Ogoune's core was previously licensed under AGPL v3; the relicensing to Apache 2.0 predates any tagged release. Any copy obtained under AGPL remains AGPL in perpetuity.

---

## v1.0.0 — March 2026

**Stable, zero external dependencies.**

### Monitoring

- [x] HTTP / HTTPS checks
- [x] TCP port checks
- [x] DNS resolution checks
- [x] SSL certificate expiry alerts (J-30, J-14, J-7, J-1)
- [x] Domain expiry alerts via WHOIS
- [x] SSL and domain metadata enrichment

### Alerting

- [x] Confirmation window — N consecutive failures before alerting (no false positives)
- [x] Flap detection — suppress alerts for unstable resources
- [x] Alert cooldown — exactly one "down" alert per incident
- [x] Timed reminders — optional re-alerts while incident is active
- [x] Component-level alert grouping — one notification for simultaneous failures
- [x] Pending notification retry on startup

### Incidents

- [x] Automatic incident lifecycle (creation, resolution)
- [x] Rich diagnostics (timing breakdown, failure classification)
- [x] Human-readable cause messages
- [x] Event timeline

### Notifications

- [x] SMTP (email)
- [x] Webhook — Slack, Google Chat, Teams, Discord, any HTTP endpoint
- [x] `enabled_by_default` : one channel covers all monitors

### Status Page

- [x] Public status page (unauthenticated)
- [x] Component-level status aggregation
- [x] 90-day uptime bar per monitor
- [x] Dual entry point — deployable on `status.yourdomain.com`
- [x] Maintenance windows (one-time + cron, suppresses false positives during planned downtime)

### Infrastructure

- [x] SQLite embedded — zero external dependencies
- [x] PostgreSQL + Redis / Asynq — full production stack
- [x] TimingWheel in-process scheduler — no Redis required
- [x] Auto-refreshing monitor detail page
- [x] API keys (`read` / `read_write` scopes)
- [x] Two-factor authentication (TOTP)
- [x] Maintenance windows (one-time + cron)
- [x] Components, Tags, Organization
- [x] YAML bulk import/export for resources
- [x] Configurable dashboards — widget layout per view, scoped by tag/component/type/manual selection

---

## H2 — Shipped

Expanding monitoring coverage, observability, and security.

### New monitor types

- [x] **Ping / ICMP** — check network reachability of any host
- [x] **Heartbeat / Push** — detect silent failures in cron jobs and background workers
- [x] **Keyword / content check** — verify a page contains an expected string, not just a 200 OK
- [x] **Protocol-aware checks** — application-layer handshake verification for Redis, MongoDB, FTP, and SSH.
  Confirms the service responds correctly at the protocol level, not just that the port is open.
  No credentials required. Extensible architecture — RabbitMQ, Kafka, and others are community contribution candidates.
- [ ] ~~**IMAP / SMTP**~~ — deferred indefinitely. Low demand, complex auth dependency. Webhook covers
  the same alerting use cases.

### Observability

- [x] **Prometheus metrics endpoint** — `GET /metrics` exposing runtime Go metrics and business metrics
  (resource status, check latency, incident counts, uptime ratios) for Grafana integration.
  Opt-in via `ENABLE_METRICS=true`. Optional bearer token auth via `METRICS_TOKEN`.

### API & Security

- [x] **Public API v1** — versioned REST API with OpenAPI spec
- [x] **Credential encryption (AES-256-GCM)** — SMTP passwords and webhook tokens encrypted at rest
- [x] **Server-side search endpoint** — `GET /api/v1/search`, ranked cross-entity search
  (monitors, incidents, app pages) powering the ⌘K command palette beyond the client-side window
- [x] **Announcements** — operator-authored, dismissible in-app banners (info/warning/success/error)

---

## H3 — Planned (Q4 2026)

This quarter focuses on the differentiators that make Ogoune stand apart: kernel-level observability via the agent, configurable escalation, and richer integrations.

### Monitoring extensions

- [x] **Protocol-aware checks — auth variants** — Redis AUTH, MySQL, PostgreSQL with encrypted credentials.
  Depends on credential encryption (AES-256-GCM) shipped in H2.
- [x] **Protocol-aware checks — broker support** — RabbitMQ (AMQP handshake), Kafka (Metadata Request).
  Community contribution candidates — architecture is extensible from H2.
- [x] **Database health checks** — shipped in v1.0.0-beta.5. Service-health signals collected on the
  connection the Postgres and MySQL protocol checks already open: connection saturation, replication
  lag, longest running query. No server extension, no server restart, no extra credential.
- [x] **Multi-location checks (self-hosted)** — shipped in v1.0.0-beta.10. Register probes
  (`ogoune-agent probe`, outbound HTTPS only), pick per monitor which locations check it and how many
  must fail ("N of M"). Silent or offline probes are never counted as failures.

### Agent device monitoring — the killer feature

- [x] **Lightweight agent (Go)** — **Linux** device monitoring agent (amd64 + arm64),
  shipped ahead of schedule in the v1.0.0-beta (specs 079-083). CPU, memory, per-mount disk, and network
  metrics streamed over a WebSocket via a reverse tunnel (agent initiates outbound connection), no
  inbound ports required. Single language across backend + agent (shared domain types via
  `pkg/agentwire`). Ships as a distroless container image + static release binaries, with a systemd
  unit and agent-down alerting. **Linux only, deliberately** — the packaging is systemd-based, and the
  servers this targets are Linux. macOS would need a launchd story and Windows a service wrapper, and
  neither is testable for us today. `nebula/self-host/agent.md` is the source of truth for platform
  support. Kernel-event capture (OOM kills, segfaults) ships with it — see Flash Correlation below.
- [x] **Flash Correlation (host metrics + kernel events)** — shipped in v1.0.0-beta.5. When a
  synthetic check fails (e.g. HTTP 502), the incident carries what the host was doing at that moment:
  the metrics the agent already streams, plus OOM kills and segfaults read from `/dev/kmsg` and cgroup
  v2 `memory.events`. The alert and the incident page open with one sentence: *"HTTP check failed:
  502 at 14:03:00. The kernel OOM-killed postgres (pid 4711) on web-01 at 14:02:47, 13 seconds
  earlier."* A time window and nothing else — it says *earlier*, never *because*. Since the next
  release an incident also records the machine it happened on, so moving a monitor does not rewrite it. No competitor offers this combination in open source today.
  > **How it works.** The agent tunnel is outbound and write-only by design: the agent pushes, the
  > backend never queries it. Correlation is therefore a backend-side join over data the agent has
  > already sent, not a request/response round trip. This needs no eBPF — plain file reads on the
  > agent side are enough for the flagship claim above.

### Status pages & branding

- [x] **Custom domain status page** — serve your status page on `status.yourdomain.com`.
- [x] **Status page branding** — custom logo (light/dark), primary color, and theme overrides on the
  public status page. The "Powered by Ogoune" credit is always shown.
- [x] **Live incident updates** — editorial updates posted during an active incident (Investigating → Identified → Monitoring → Resolved), shown live on the public status page alongside the auto-detected uptime. Closes the loop between automatic detection and the planned Postmortem editor. Optional follow-ups not yet shipped: scheduled maintenance announcements, manual component degradation override, subscriber notifications (email/RSS).

### Reporting

- [x] **Scheduled reports** — monthly health report (fixed schedule, first day of the month),
  shipped ahead of schedule in v1.0.0-beta. Covers all resources. Sent via configured SMTP channel.
  Toggle on/off in settings. No configuration required.
- **Non-goal: correlation reports.** No aggregate of incidents "caused by" a kernel event. Flash
  Correlation is a co-occurrence inside a time window; a report titled "caused by" promotes it to
  causality, summed and numbered, in a document that gets forwarded. May be revisited under
  Custom reports, and only as "incidents with X observed in the window".

### Alerting & integrations

- [x] **PagerDuty channel** — Events API v2: opens an alert when an incident is confirmed and resolves the
  same alert on recovery.
- [ ] **Escalation policies** — native multi-step alert ladders. No PagerDuty required. Policies can be
  created and ordered, but nothing runs them yet.
  Step N → wait X minutes → step N+1, with different channels per step.
- [x] **Cloud integrations — Cloudflare** — shipped in v1.0.0-beta.11. Connect an account with a read-only
  API token, discover hostnames, review and import them as monitors. Imported monitors show their origin
  (beta.12).
- [ ] **Cloud integrations — other providers** — Vercel, Coolify, Azure. Not scheduled. The provider
  interface (`internal/cloud`) is provider-neutral.

### Security & encryption

- [x] **Vault-backed credential encryption** — HashiCorp Vault (KV v2) as the key provider
  instead of `APP_SECRET_KEY`, plus `ogoune rekey` to re-encrypt existing data. Shipped in v1.0.0-beta.9.
- [ ] **Other key providers** — AWS KMS, Azure Key Vault, GCP Secret Manager. Not scheduled.

### Toolbox & utilities

- [x] **Toolbox** — one-off network checks. DNS lookup, Port scanner, SSL checker, WHOIS lookup. Manual
  triggers, no scheduling. CTA "Save as monitor" from results.

### Compliance (basic)

- [x] **GDPR compliance tools — basic** — user data export (full JSON dump) and data erasure flow,
  shipped in v1.0.0-beta.9. Privacy dashboard in Account Settings.

---

## Ideas, not scheduled

Some of these were once planned for a paid edition that no longer exists. Nobody is working on them; they are listed so that you can say whether they matter to you, or build one. Open a [discussion](https://github.com/denisakp/ogoune/discussions) before starting: most touch authentication or data ownership.

- [ ] **Roles** — owner, admin, member and viewer, with an invitation flow, on a single install.
- [ ] **SSO** — OIDC or SAML sign-in.
- [ ] **Audit log** — who did what, when, filterable and exportable.
- [ ] **Custom reports** — other frequencies, scope by tag or component, several recipients.
- [ ] **Uptime reports as PDF / CSV.**
- [ ] **Shared dashboards** — a public or team link to a dashboard.
- [ ] **Several status pages** on one install.
- [ ] **On-call schedules** — rotations and override windows on top of escalation policies.
- [ ] **PagerDuty acknowledgement sync** — from PagerDuty back to Ogoune.
- [ ] **Data retention per category.**

Dropped: managed Cloud, billing, hosted onboarding, contractual SLA, managed check regions, the Cloud mobile app, certified (FIPS / HIPAA) configurations, removal of the "Powered by Ogoune" credit as a paid option, and multi-tenancy ([ADR 0013](./adrs/0013-single-tenant-instance-per-customer.md)). OpsGenie is dropped too: Atlassian ends it on 2027-04-05.

---

## H4 — Long-term vision (2027+)

- [ ] **Flash Correlation — eBPF depth** — the signals that genuinely require kernel instrumentation:
  syscall latency, TCP retransmits, packet drops. Via `cilium/ebpf`. Deferred out of H3 deliberately:
  the differentiator is the correlation, not the capture, and Flash Correlation ships without it.
  eBPF carries a real cost (BTF/CO-RE kernel floor, `bpf2go` toolchain, privileged load, Linux-only
  dev environment) for the least legible signals.
  > **Note:** A Zig rewrite for sub-3MB footprint was previously planned and dropped. eBPF tooling is
  > mature in Go (Cilium, Datadog, Parca, Pixie all ship Go+eBPF in prod), Zig is pre-1.0 with weak
  > Windows/macOS coverage, and footprint <30MB is not a real adoption blocker. If a future profile
  > proves footprint matters commercially, Rust would be preferred over Zig for eBPF ecosystem maturity.
- [ ] **Slow query analysis (via agent)** — per-query performance and regression detection on
  Postgres/MySQL, read locally by the agent (`performance_schema`, log files) rather than over a
  network credential. Split out of the H3 "Database query performance" item. **Exploratory —
  APM boundary, re-arbitrate before committing.** Two reasons it is not in H3: `pg_stat_statements`
  requires `shared_preload_libraries` and therefore a **server restart**, which is fatal to trial
  adoption; and per-query analysis sits against the APM boundary this roadmap declares out of scope.
- [ ] **Log aggregation lite** — structured logs shipped by the host agent (kernel events, host state at
  failure moments). Not a full log search engine; a timeline view tied to incidents.
- [ ] **AI / Predictive analytics** — detect anomalies before they cause incidents. Use the agent metrics
  + incident history. Run locally (no LLM API calls required).
- [ ] **MCP integration** — conversational monitoring via Claude / ChatGPT / your local Llama. Read-only,
  query state and incidents via natural language.
- [ ] **Phone call alerts** — for critical incidents needing to wake someone up. Twilio integration,
  bring-your-own-credentials.

---

## Explicitly out of scope

| Feature | Reason |
|---|---|
| **Real User Monitoring (RUM)** | Different product category. Sentry, PostHog, Datadog RUM territory. Scope creep mortal. |
| **Synthetic transaction monitoring** (multi-step scripted user journeys) | Massive scope (Playwright sandbox), different category from synthetic checks. |
| **Full distributed tracing** (Jaeger/Tempo replacement) | Massive infrastructure cost, different category. We accept OTLP and enrich, but don't store traces. |
| **Full log search engine** (Elastic/Loki replacement) | Different category. We ship lite log aggregation from the agent, no full-text search engine. |
| **Custom scripting language for checks** | Sandboxing nightmare, RCE attack surface. Use webhooks / heartbeats instead. |
| **APM SDKs** (Java/Python/Node auto-instrumentation) | Different category. Use OpenTelemetry SDKs + send to Ogoune via OTLP. |
| **Browser / synthetic monitoring** (visual diff, headless browser) | Different product scope. Use Checkly, Better Stack. |
| **SCIM / HRIS provisioning** | Needed only at 500+ users per org. Not before Q4 2027 at earliest. |
| **SMS notifications** | Low adoption — Webhook covers the same use cases. Phone call is the escalation channel. |
| **IMAP / SMTP checks** | Low demand — TCP check covers port-level verification; complex auth adds risk without proportional value. |
| **Digest / real-time notification batching** | Uptime alerts are time-critical — batching defeats the purpose. See Scheduled reports instead. |

---

## What changed

- **December 2026** — the Enterprise Edition and the hosted offer are dropped; Ogoune is fully open source ([ADR 0014](./adrs/0014-fully-open-source.md)).
- **May 2026** — H3 was rebalanced. Database query performance was added, then split: health checks stayed in H3, per-query analysis moved to H4. The agent shipped in Go, not Zig. Three features were cut to avoid scope creep: RUM, synthetic transactions, full distributed tracing.

---

## How to influence this roadmap

- **[GitHub Discussions](https://github.com/denisakp/ogoune/discussions)** — propose features, explain why they matter
- **[GitHub Issues](https://github.com/denisakp/ogoune/issues)** — bugs and well-defined requests
- **Upvote** existing issues to signal demand
- **Open a PR** — see [CONTRIBUTING.md](../CONTRIBUTING.md)

We read everything. We always explain when we decline something.

---

*Built by [@denisakp](https://github.com/denisakp). See [GOVERNANCE.md](../GOVERNANCE.md) for how the project is run.*
