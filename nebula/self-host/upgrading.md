# Upgrading

Upgrades are designed to be boring: pull the new version, start it, done. This page is what "done" rests on, and the few things worth knowing per version.

## Before you start

**Take a backup.** Migrations are additive and tested, and there is still no downgrade path — a rollback is a restore.

```bash
# SQLite: stop the server first, then copy the file (and its -wal / -shm if present)
cp ogoune.db ogoune.db.bak

# PostgreSQL
pg_dump "$DATABASE_URL" > ogoune-$(date +%F).sql
```

## The order

1. **Server first.** Start the new version. It runs the pending migrations at startup and refuses to serve traffic if any fails — the log names the migration and what to do. A server that says `API server listening` has finished migrating.
2. **Agent second**, on every host. Not urgent: a newer server accepts an older agent unchanged. Until the agent is upgraded, its host page shows *this agent version does not report what it can observe*, and features that live in the agent (filesystem grouping, kernel capabilities) are absent for that host.

The reverse order also works — a newer agent streams to an older server — but what the new agent sends beyond what the old server knows is not stored.

## What is guaranteed

Every build is tested by restoring a database **written by an earlier released version** (both SQLite and PostgreSQL), running the new migrations against it, and checking that every table survives with the same rows, byte-for-byte on the columns that existed before. The releases covered are v1.0.0-beta.4 and every release from v1.0.0-beta.7 to v1.0.0-beta.13. A migration that rewrote or dropped existing data would not pass CI.

Migrations are forward-only and additive. A migration file is never edited after release; a correction is a new migration.

## Rolling back

Stop the new version, restore the backup, start the previous version. The previous version does not know the new columns and does not need to — it never reads them — but the safe path is the restore, not running an older binary on a newer schema.

## Per-version notes

Only what changes for an operator. Full detail is in the [release notes](https://github.com/denisakp/ogoune/releases).

### v1.0.0-beta.14
- One migration, additive (`0040`): tables for escalation runs and acknowledgements. No setting is required.
- **Escalation policies now run.** They were saved but never executed. Disable those you do not want before upgrading; every enabled one alerts its channels from the next incident. Incidents already open do not escalate.
- **With PostgreSQL + Redis, the first start deletes old data.** The daily cleanup never ran in this mode. To keep more than the defaults, raise `HOST_METRICS_RETENTION_DAYS` (30), `HOST_EVENTS_RETENTION_DAYS` (90) or `NOTIFICATION_RETENTION_DAYS` (90) before upgrading. Host metrics older than `HOST_METRICS_RAW_WINDOW` (7 days) are thinned to one sample a minute.
- **Expect some late messages:** a recovery alert for each incident an earlier defect left open and, with PostgreSQL + Redis, alerts for certificates and domains close to their end, and last month's report if reports are enabled.
- **On SQLite, recurring maintenance windows start applying.** They never became active before. Delete those you no longer want.
- **Renew the address of a webhook or Slack channel** if a send failed and others can read your incidents or logs: the error kept the full address, and stored entries are not rewritten.
- Heartbeat monitors can now appear as down on the status page.
- Upload your status page logo again. Logos now go to `UPLOADS_DIR` (`/data/uploads` in the image).

### v1.0.0-beta.13
- No migration. Nothing to configure.
- **If you run Docker without `SQLITE_PATH`, move your database before recreating the container.** It is inside the container (`/app`), not in the volume, and is lost with it. Copy all three files, because most of the data can be in `ogoune.db-wal`:

  ```bash
  docker stop ogoune
  mkdir ogoune-db
  for f in ogoune.db ogoune.db-wal ogoune.db-shm; do docker cp ogoune:/app/$f ogoune-db/; done

  docker run --rm -u root -v ogoune_data:/data -v "$PWD/ogoune-db:/from" --entrypoint sh \
    ghcr.io/denisakp/ogoune:v1.0.0-beta.13 -c 'cp /from/* /data/ && chown ogoune:ogoune /data/*'
  ```

  Then recreate the container with the same `APP_SECRET_KEY` and `SQLITE_PATH=/data/ogoune.db`. Keep the old one (`docker rename ogoune ogoune-old`) until you have logged in and seen your monitors.
- `ENTERPRISE_LICENSE_KEY` is ignored and can be removed. "Powered by Ogoune" is always shown on the public status page.

### v1.0.0-beta.12
- No migration. Nothing to configure.
- A monitor imported from a cloud account now shows where it came from, on its page and in `GET /api/v1/monitors/{id}` (`origin`).

### v1.0.0-beta.11
- One migration, additive (`0039`): tables for cloud connections and the origin of imported monitors. Nothing to configure; no call to a cloud provider is made until you connect an account.
- Stored cloud tokens are encrypted like your other secrets and are converted by `ogoune rekey`. They appear in a user's data export (without the token) and are deleted with their creator's account.
- The release agent binary is smaller (about 8 MB) because it no longer carries the database and broker drivers a probe never uses.

### v1.0.0-beta.10
- One migration, additive (`0038`): tables for probe locations and check rounds. Nothing to configure; monitors with no extra location write nothing new.
- **Encrypted values are now written in a versioned form** (`ogv1:…`) that earlier releases cannot read. Back up before upgrading, upgrade every instance, and do not roll back after. Everything written earlier is still read; `ogoune rekey --verify` shows what is left to convert.
- The agent gains a `probe` mode (about 17 MB instead of 11 MB). Host-mode agents from beta.7 keep working unchanged.

### v1.0.0-beta.9
- One migration, additive: notification channels can be disabled, and erasures are recorded. Existing channels stay enabled; nothing to configure.
- **Do not go back to an earlier version after erasing someone's data.** Earlier versions do not know about disabled channels and would send to them again. Before any erasure, rolling back is the usual restore.
- Two-factor backup codes shown by a setup made before this version were never stored: set up two-factor again to get a working set.
- Every build from here on is also tested by upgrading a database written by beta.8.

### v1.0.0-beta.8
- Nothing to do: no migration, no configuration change, agent unchanged since beta.7.
- Every build from here on is tested by upgrading databases written by beta.4 and beta.7.

### v1.0.0-beta.7
- Two migrations, both additive: an incident records the machine and the agent capabilities it saw when it opened. Nothing to configure.
- Incidents from before this version show *inferred* for the machine and *not known* for capabilities, permanently — there is nothing recorded to backfill from.
- Upgrade the agent to get the capability declaration and one-entry-per-filesystem host metrics.

### v1.0.0-beta.6
- One migration, a renumbered file (`0026_report_settings` → `0034`) that re-applies as a no-op on databases that already ran it.
- The server now refuses to start when two migration files share a version number. A fresh install is unaffected.

### v1.0.0-beta.5
- **Security.** Fixes an unauthenticated account takeover through the password-initialisation endpoint (GHSA-9jv8-xmw9-c9f3, critical). Every install on beta.4 or earlier should upgrade immediately.
- There is no default admin password any more. On first boot without `AUTH_PASSWORD`, the server generates one and prints it in the log; set `AUTH_PASSWORD` to make it permanent.
- If you run the host agent, upgrade both server and agent.

### Earlier betas
- Upgrade to beta.5 or later before anything else, for the security fix above.
