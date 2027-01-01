# Self-hosting

Ogoune runs in two modes depending on your scale.

| | Single instance | PostgreSQL + Redis |
|---|---|---|
| Database | SQLite (in-process) | PostgreSQL |
| Scheduler | TimingWheel (in-process) | Asynq (Redis) |
| To run | One container | Three containers |

- [Single instance (SQLite)](/self-host/single-instance) — one container, no external dependency
- [PostgreSQL + Redis](/self-host/production) — for a larger fleet
- [Configuration](/self-host/configuration) — environment variables
- [Upgrading](/self-host/upgrading) — backup, order, what is guaranteed, per-version notes
- [Troubleshooting](/self-host/troubleshooting) — the usual problems and their fix
- [Compatibility](/self-host/compatibility) — what semver covers, and what it does not
