# Introduction

Ogoune is an uptime monitoring app that **confirms failures before alerting**. Instead of paging you on the first failed check, it requires _N consecutive failures_ before opening an incident — so a 2-second network blip never wakes you up.

## One edition, two ways to run it

Ogoune is fully open source under Apache 2.0. There is no paid edition: every feature is available in both setups.

| | Single binary | Production |
|---|---|---|
| Database | SQLite (in-process) | PostgreSQL |
| Scheduler | TimingWheel (in-process) | Asynq (Redis) |
| Scaling | Single binary | Stateless API + external workers |

## Built with AI

By the maintainer's estimate, more than 80% of Ogoune's code is attributable to AI, using spec-driven development with GitHub's [Spec Kit](https://github.com/github/spec-kit). The maintainer tests the features and every change passes automated checks, but AI can still be wrong and you may hit a bug nobody found. If so, please [open an issue](https://github.com/denisakp/ogoune/issues), or follow the [security policy](https://github.com/denisakp/ogoune/blob/main/SECURITY.md) for a security problem.

## Where to go next

- [Quickstart](/guide/quickstart) — run Ogoune locally in minutes
- [Core concepts](/guide/concepts) — monitors, checks, incidents
- [Self-hosting](/self-host/) — deploy for real
