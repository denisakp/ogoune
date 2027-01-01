<div align="right">
  <img src="./docs/assets/logo.png" width="40" alt="Ogoune" />
</div>

# Ogoune

**Uptime monitoring that confirms before it cries wolf.**

![License: Apache 2.0](https://img.shields.io/badge/license-Apache_2.0-blue)
![Version](https://img.shields.io/badge/version-v1.0.0--beta-yellow)
![Go](https://img.shields.io/badge/go-1.24%2B-00ADD8)
![Vue](https://img.shields.io/badge/vue-3.x-4FC08D)
![Docker](https://img.shields.io/badge/docker-ready-2496ED)
[![GitHub Stars](https://img.shields.io/github/stars/denisakp/ogoune?style=flat)](https://github.com/denisakp/ogoune)
[![GitHub Actions](https://img.shields.io/badge/GitHub%20Actions-passing-brightgreen?logo=github)](https://github.com/denisakp/ogoune/actions)
[![Documentation](https://img.shields.io/badge/docs-ogoune.com-6E56CF)](https://docs.ogoune.com)

Ogoune monitors your websites, APIs, and services. When something goes down, it **verifies the failure** before 
alerting you. No more 3am pages for a 2-second network blip.

> Most monitoring tools alert on the first failed check. Ogoune confirms failures before creating an incident.
> Every alert is real.

<img src="./docs/assets/dashboard.png" alt="Ogoune Dashboard" width="100%" style="border-radius: 8px; margin-top: 16px;" />

📚 **Documentation:** [docs.ogoune.com](https://docs.ogoune.com) — guides, self-hosting, and the API reference. Source in [`nebula/`](./nebula/) (VitePress).

---

## Get started

Choose your own email and password in the first block (avoid `$` in the password), then run both:

```bash
cat > ogoune.env <<EOF
APP_SECRET_KEY=$(openssl rand -hex 32)
AUTH_EMAIL=admin@example.com
AUTH_PASSWORD=change-me-now
SQLITE_PATH=/data/ogoune.db
EOF

docker run -d \
  --name ogoune \
  --restart unless-stopped \
  -p 9596:9596 \
  -v ogoune_data:/data \
  --env-file ogoune.env \
  ghcr.io/denisakp/ogoune:v1.0.0-beta.13
```

Open **http://localhost:9596** and log in with that email and password. Your data lives in the `ogoune_data` volume.

Keep `ogoune.env`: it holds the key that encrypts your stored credentials. If you lose it, they cannot be recovered.

No PostgreSQL. No Redis. No reverse proxy. One container.

<details>
<summary>Or with Docker Compose</summary>

```bash
git clone https://github.com/denisakp/ogoune.git
cd ogoune
cp .env.example .env   # then set the four values below
docker compose up -d
```

```env
APP_SECRET_KEY=   # required, output of: openssl rand -hex 32
JWT_SECRET=       # required, another: openssl rand -hex 32
AUTH_EMAIL=       # your admin login
AUTH_PASSWORD=    # your admin password
```

Open **http://localhost:9596**.

Defaults to **SQLite + in-process scheduler** — no external dependencies.

To switch to the full stack (PostgreSQL + Redis), set these in your `.env`:

```env
COMPOSE_PROFILES=full
DB_DRIVER=postgres
DATABASE_URL=postgres://ogoune:ogoune@postgres:5432/ogoune?sslmode=disable
SCHEDULER_MODE=asynq
REDIS_URL=redis:6379   # host:port, no redis:// prefix
```

</details>

---

## The story

Ogoune started in 2023 in a student room in Casablanca, Morocco. I was in my second year of engineering school, and we had just finished a course on distributed systems, part of which covered monitoring. I found it far too complicated to install and configure a whole stack of tools just to be told whether something is up or down. So I set out to build my own.

The first version was in Node.js. On my professor's advice I soon moved to Go, which I learned along the way, writing it all by hand.

I was convinced it would be the project of the century. It was not. I tried to turn it into a SaaS, and after nine months I had zero customers.

So Ogoune is now fully open source. Everything I know, I learned for free from what other people shared online, and this is my way of saying thank you. A few people use it, and I will keep actively maintaining it for them.

Today I no longer write everything by hand: AI helps me write the code, through spec-driven development with GitHub's [Spec Kit](https://github.com/github/spec-kit). I decide what gets built, and I test it ([how it's built](#how-its-built)).

— [Denis](https://github.com/denisakp)

---

## Why Ogoune

**The false positive problem.** Most open-source monitors alert the moment a single check fails. Network hiccups, DNS
timeouts, rolling deploys, they all trigger alerts. After a few weeks, you stop reading them. Then you miss the real
outage.

Ogoune solves this by **confirming every failure** before alerting:

```
Check 1 → DOWN  →  waiting 30s, not alerting yet...
Check 2 → DOWN  →  confirmed. incident created. alert sent. ✓

Check 1 → DOWN  →  waiting 30s...
Check 2 → UP    →  false positive. no incident. no noise. ✓
```

Configure per monitor:

```
confirmation_checks: 2     # failures before alerting
confirmation_interval: 30s # gap between confirmation checks
```

Set `confirmation_checks: 1` to restore immediate alerts.

---

## What you get

| | |
|---|---|
| HTTP / HTTPS checks | Monitor websites and APIs |
| TCP port checks | Monitor any service port |
| DNS checks | Verify DNS resolution |
| ICMP ping checks | Optional host reachability monitoring when the runtime has raw-socket capability |
| Heartbeat / Push monitoring | Verify cron jobs and background workers actually ran |
| Keyword / content check monitor | Verify response body contains (or does not contain) a string — catches HTTP 200s with degraded content |
| Protocol-aware monitors | Redis (PING + optional `AUTH`), MongoDB (BSON hello), FTP, SSH, MySQL & PostgreSQL (TCP fallback or authenticated handshake), RabbitMQ (AMQP 0-9-1 `connection.start` handshake), Kafka (Metadata Request v1 against a comma-separated bootstrap broker list with sequential failover). TLS is auto-detected from the target URL (`rediss://`, `?tls=true`, `sslmode=require`). Credentials are encrypted at rest with AES-256-GCM. |
| SSL expiry warnings | Get notified before certs expire |
| Domain expiry warnings | Get notified before domains expire |
| Confirmation window | N consecutive failures before alerting |
| Flap detection | Suppress alerts for unstable resources |
| Alert grouping | One notification for simultaneous component failures |
| Incidents & timeline | Full lifecycle with rich diagnostics |
| SMTP notifications | Email alerts |
| Slack, PagerDuty, webhook | Chat alerts, on-call paging, or JSON to any HTTP endpoint |
| Status page | Public page for your customers |
| Maintenance windows | One-time, and recurring (cron) with PostgreSQL + Redis |
| 2FA | TOTP-based two-factor auth |
| Tags & components | Organize your monitors |
| API keys | Programmatic access (`read` / `read_write`) |
| Uptime statistics | 2h / 24h / 7d / 30d aggregates |
| Bulk import / export | Onboard or migrate hundreds of monitors via YAML — see [bulk import & export](https://docs.ogoune.com/guide/import-export) |

---

## Zero dependencies

By default, Ogoune runs on **embedded SQLite** with an **in-process scheduler**.

```env
DB_DRIVER=sqlite               # Default
DB_DRIVER=postgres             # Production
SCHEDULER_MODE=timingwheel   # Default
SCHEDULER_MODE=asynq         # Production (requires Redis)
```

---

## Comparison

| | Ogoune | Uptime Kuma | UptimeRobot | Prometheus + Alertmanager |
|---|---|---|---|---|
| Self-hosted | ✅ | ✅ | ❌ | ✅ |
| Zero dependencies | ✅ | ✅ | — | ❌ |
| False positive protection | ✅ | ❌ | ❌ | Manual |
| Flap detection | ✅ | ❌ | ❌ | Manual |
| SSL + domain expiry | ✅ | ✅ / ❌ | Paid | Manual |
| DNS monitoring | ✅ | ✅ | Paid | Manual |
| Open source | Apache 2.0 | MIT | ❌ | Apache 2.0 |
| Go backend | ✅ | ❌ | — | ✅ |
| Setup complexity | Low | Low | None | Very high |

---

## Configuration

Everything is configured through environment variables — start from
[`.env.example`](./.env.example). Only `APP_SECRET_KEY` (64-char hex,
`openssl rand -hex 32`) is required; Docker Compose also asks for `JWT_SECRET`.

The full documentation is on **[docs.ogoune.com](https://docs.ogoune.com)**: [quickstart](https://docs.ogoune.com/guide/quickstart),
[every variable](https://docs.ogoune.com/self-host/configuration), [PostgreSQL + Redis](https://docs.ogoune.com/self-host/production),
[upgrading](https://docs.ogoune.com/self-host/upgrading) and [troubleshooting](https://docs.ogoune.com/self-host/troubleshooting).

---

## Roadmap

See [docs/roadmap.md](./docs/roadmap.md) for the full roadmap.

**Shipped since v1.0:** Keyword checks, Prometheus metrics, protocol-aware monitors,
bulk import/export, heartbeat monitoring, API v1, credential encryption.

---

## Observability

Ogoune exposes a Prometheus-compatible `GET /metrics` endpoint (opt-in via
`ENABLE_METRICS=true`, optional bearer token). Metric catalogue, access modes,
and scrape config: [Observability](https://docs.ogoune.com/self-host/observability).

---

## How it's built

Ogoune began in 2023 as a student project written by hand, without AI ([the story](#the-story)). As AI coding tools matured, they took over most of the writing: by the maintainer's estimate, **more than 80% of the code in this repository is now attributable to AI**. It is written with [Claude Code](https://claude.com/claude-code) using spec-driven development with GitHub's [Spec Kit](https://github.com/github/spec-kit).

The maintainer sets the direction, owns the architecture decisions ([ADRs](./docs/adrs/)), reviews and merges every change, tests the features, and is accountable for each release. Every feature starts from a written spec, and every change must pass the race-detector test suite, dual-dialect (SQLite + Postgres) contract tests, linting, SonarQube and a license audit before merge. Details in [CONTRIBUTING.md](./CONTRIBUTING.md#ai-assisted-development).

**AI can still be wrong.** You may hit bugs that neither the maintainer nor the agents found during development. If you do, please [open an issue](https://github.com/denisakp/ogoune/issues). For a security problem, follow [SECURITY.md](./SECURITY.md) instead of opening a public issue.

---

## Contributing

Ogoune welcomes contributions. See [CONTRIBUTING.md](./CONTRIBUTING.md).

Contributions are accepted under Apache 2.0, the licence of the project. There is no CLA to sign.

- **Report bugs** → [GitHub Issues](https://github.com/denisakp/ogoune/issues)
- **Request features** → [GitHub Discussions](https://github.com/denisakp/ogoune/discussions)
- **Good first issues** → [`good first issue`](https://github.com/denisakp/ogoune/labels/good%20first%20issue)

---

## Licence

Ogoune is fully open source under the **Apache License 2.0** — see [LICENSE](./LICENSE). There is no paid edition and no locked feature. You can use, modify, self-host and redistribute it, including commercially.

**If you redistribute Ogoune or something based on it**, the licence requires you to pass on the licence text and the copyright and attribution notices, including the content of [NOTICE](./NOTICE).

**If you use Ogoune in your own project**, a visible mention with a link to this repository is appreciated. It is a request, not a licence condition.

The name has its own short policy for forks: see [TRADEMARK.md](./TRADEMARK.md). How the project is run: [GOVERNANCE.md](./GOVERNANCE.md).

**Prior licensing**: Ogoune's core was previously licensed under **AGPL v3**. The relicensing to Apache 2.0 predates any tagged release — no version was ever published under AGPL. Any copy obtained under AGPL remains governed by AGPL.

---

<div align="center">

Built with ❤️ by [Denis Yaovi](https://github.com/denisakp)

**[⬆ Back to top](#ogoune)**

</div>