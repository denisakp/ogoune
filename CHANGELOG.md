# Changelog

All notable changes to this project will be documented in this file. Format
follows [Keep a Changelog 1.1.0](https://keepachangelog.com/en/1.1.0/).

## [Unreleased]

### Changed

- **Escalation policies are now run. Check yours before upgrading.** Policies you saved earlier were never executed; every enabled one starts alerting its channels at the next incident. Disable those you do not want. Incidents already open at the upgrade do not escalate.

### Added

- **Escalation.** While an incident stays open, a policy alerts more channels step by step, on top of the usual alert. Steps wait during maintenance and flapping, survive a restart, and each alerted channel gets one recovery message. It works the same on SQLite and on PostgreSQL + Redis. See [the guide](https://docs.ogoune.com/guide/escalation).
- **Acknowledge an incident,** from its page or with `POST /api/v1/incidents/{id}/acknowledge`. The escalation and the reminders stop; the incident stays open. The page shows who acknowledged and when.
- **The incident page shows what the escalation did:** each step, its channels and results, when the next one is due and why it waits or ended.
- **The Escalation page shows real figures** and flags a policy that covers no monitor or a step that reaches nobody. `GET /api/v1/escalation/overview` returns the same data.
- Acknowledgements are part of the personal data export, and erasing an account removes its name from them.

### Security

- **The address of a webhook or Slack channel is no longer written in clear when a send fails.** The error kept the full URL, which holds the secret, in the incident timeline, the notification records and the logs. Entries already stored are not rewritten: if a send failed and others can read your incidents or logs, renew that address.

### Fixed

- **A heartbeat monitor alerts every time, and says when the job is back.** When a ping was missed, the monitor stayed "up" and its incident was never closed: no recovery alert, and no alert at all for later misses. It now goes down, recovers at the next ping, and alerts again. It also stays silent during a maintenance window. **Heartbeat monitors can now appear as down on your status page.**
- **With PostgreSQL + Redis, a missed heartbeat no longer stops the server.**
- **An incident is closed when its monitor flaps and then comes back up.** It stayed open for ever, without a recovery alert.
- **Incidents left open by these defects are closed after the upgrade,** at the next successful check or ping. Each one sends its recovery alert, even for an old outage.
- **Recurring maintenance windows work on SQLite.** They were saved but never became active, so checks went on alerting during the slot. They now open and close on time, in the timezone you chose, and a restart in the middle of a slot changes nothing. **A recurring window you created earlier on SQLite starts applying after the upgrade:** check that you still want it.
- **The "until" date of a recurring window includes that day** when set from the web interface.
- **An uploaded status page logo is displayed and kept.** It was stored where the server did not serve it, outside the volume. Logos now go to `UPLOADS_DIR` (`/data/uploads` in the image) and also show on a custom domain. Upload your logo again after upgrading.
- **A policy can be created from the Escalation page.** The form sent the wrong value for channels and every save was refused. Components, tags and channels are now picked by name.
- **The incident page no longer shows a failed notification as sent.** Reminders are listed too, one entry per channel with its result.
- **Heartbeat monitors keep working after a restart without Redis.** At start they were put among the monitors to check, which gave them the status `error`, and a missed heartbeat was then never reported. Monitors left in that state are watched again.
- **A heartbeat monitor with values out of range is refused with a clear message.** Creating one, or importing it from YAML, answered 500. It now answers 422 and says which value is wrong.
- **With PostgreSQL + Redis, the server starts 10 seconds sooner.** It waited for a worker that was already running.
- **The web interface no longer calls an address that does not exist.** Every page load asked for `/api/v1/me/onboarding-state` and got a 404.
- **With PostgreSQL + Redis, the daily tasks run.** They were queued in Redis but never executed: no certificate or domain expiry alert, no automatic monthly report, no cleanup of old data. They now run at startup, then once a day, as on SQLite. **The first start after the upgrade catches up:** it alerts for every certificate or domain already inside its alert window, sends last month's report if reports are enabled, and deletes what is older than your retention settings (in-app notifications 90 days, host metrics 30 days and one sample a minute after 7 days, kernel events 90 days by default). To keep more, raise `NOTIFICATION_RETENTION_DAYS`, `HOST_METRICS_RETENTION_DAYS` or `HOST_EVENTS_RETENTION_DAYS` before upgrading.
- **One expiry alert instead of several.** A certificate found 6 days before its end alerted again on the next days, for the 14-day then the 30-day threshold. Only the closest threshold alerts now.
- **Thinning old host metrics no longer blocks PostgreSQL.** With a few hosts the query could run without end.
- **Old in-app notifications are also deleted at startup,** so an instance restarted every day does not keep them for ever.
- **Cancelling the escalation policy form drops the changes.** They came back the next time the form was opened.
- **Links to a page of the documentation site work.** `docs.ogoune.com/guide/quickstart` and every other direct link answered 404; only navigation from the home page worked.
- **The documented heartbeat address is the right one.** The old guide gave `/ping/<slug>`; the server answers `200` there and records nothing, so the job looked dead. Use `/api/ping/<slug>`, as shown on the monitor's page.
- **The import example and its JSON Schema match the server.** They used keyword modes that do not exist (`present`, `absent`) instead of `contains` and `not_contains`.
- **The "Community" badge is gone from the monthly report card.** There is only one edition.

### Documentation

- **One place for user documentation: [docs.ogoune.com](https://docs.ogoune.com).** The long guide, the import, Prometheus and settings pages in `docs/` are merged into the site, checked against the code, with a full configuration reference and a troubleshooting page. `docs/` keeps decisions, architecture, the roadmap and runbooks.
- `docs/business-model.md` is now `GOVERNANCE.md`. A pull request template is added, and the contributing guide gives commands that work.
- The remaining "Community" and "hosted" wording is replaced by what it meant: SQLite, or PostgreSQL + Redis. The page `/self-host/community` is now `/self-host/single-instance`; the old address redirects.
- New pages: announcements, toolbox and escalation. The incident, agent, encryption-key and concept pages no longer describe behaviour that changed in earlier betas.

### Known issues

- **With PostgreSQL + Redis, a recurring maintenance window ignores its timezone and effective dates.** It starts at the time of the cron expression in UTC.
- **The dark logo and the favicon of the status page are stored but not shown.**

## [1.0.0-beta.13] - 2027-01-01

### Changed

- **Ogoune is now fully open source.** Everything is under Apache 2.0; the planned Enterprise Edition and managed Cloud are dropped (ADR 0014). No Enterprise feature had ever shipped, so no feature is lost. If you redistribute Ogoune, keep `LICENSE` and `NOTICE`.
- **`ENTERPRISE_LICENSE_KEY` is ignored.** You can remove it from your environment. The only thing it did was hide "Powered by Ogoune" on the public status page; that credit is now always shown.
- **The "Powered by Ogoune" link points to the GitHub repository.** It pointed to a domain that does not answer.
- **Contributions no longer need a CLA.** They are accepted under Apache 2.0.
- API responses keep the `edition` field, always `community`, and `powered_by_required`, always `true`. No database migration.

### Removed

- **"Available on Enterprise" placeholders.** The disabled Share button, Team and Public dashboard cards, the empty Shared filter and the Custom Reports banner advertised features that did not exist.

### Fixed

- **The quick start works again.** The documented `docker run` command used the wrong port, omitted the mandatory `APP_SECRET_KEY`, gave a default login that no longer exists, and would have written the database outside the volume. If you run the container without `SQLITE_PATH=/data/ogoune.db`, move `/app/ogoune.db*` to the volume before recreating it; the release notes give the commands.
- **Docker Compose starts on SQLite as documented.** `.env.example` selected PostgreSQL and Redis; it now selects SQLite and the in-process scheduler, and no longer ships a sample password or JWT secret. `docker-compose.yml` passes `AUTH_EMAIL` and `AUTH_PASSWORD` to the server.
- **Full-stack instructions use a Redis address the server accepts.** `REDIS_URL` is a plain `host:port`; with the documented `redis://` prefix no check ever ran.

### Documentation

- **The story of the project** is told in the README: where it comes from and why it is now fully open source.
- **AI disclosure.** The README, the contributing guide and the docs site now say that, by the maintainer's estimate, more than 80% of the code is attributable to AI, that bugs may remain, and where to report them.

## [1.0.0-beta.12] - 2026-12-10

### Added

- **A monitor imported from a cloud account now says so.** The monitor page shows "Imported from Cloudflare · <connection name>" with a link to the connection, and `GET /api/v1/monitors/{id}` returns an `origin` object (`null` for every other monitor, and on list responses). The origin stays after the connection is removed, with the connection name kept as plain information.

## [1.0.0-beta.11] - 2026-12-09

### Fixed

- **Creating an ICMP monitor while ICMP is unavailable now says so.** With `ENABLE_ICMP` off (or no raw-socket capability) `POST /api/v1/monitors` answered a generic 500 "failed to create monitor". It now returns 503 with the reason.
- **A probe that cannot send ICMP no longer offers ICMP checks.** It declared ICMP unconditionally, so a probe without the privilege (or `ping_group_range`) would have reported every ICMP monitor as down. It now offers ICMP only when it can open an ICMP socket, and logs once when it cannot.

### Added

- **Cloud integrations: import monitors from a cloud account (Cloudflare first).** Connect a Cloudflare account with a read-only API token under Settings → Cloud, discover the hostnames it holds, review them and import the ones you want as web or DNS monitors, with the notification channels you pick. Nothing is created before you confirm, and re-running discovery never proposes a duplicate. The token is encrypted at rest, never returned or logged, and re-encrypted by `ogoune rekey`. Removing a connection keeps the monitors it created. Connections appear in a user's data export (without the token) and are deleted with their creator's account. See `nebula/self-host/cloud-integrations.md`.
- **Probe offline and recovery notices can also be emailed.** With `AGENT_DOWN_EXTERNAL_DELIVERY=true` (the setting host alerts already use), a location going offline or coming back is sent to your oldest SMTP channel as well as the in-app feed. Off by default.

### Changed

- **The release agent binary is smaller.** It is built without the protocol strategies and their database and broker drivers, which a probe never runs. `make check-agent-deps` (part of `make ci-local`) fails if a driver creeps back into the agent.

## [1.0.0-beta.10] - 2026-12-08

### Fixed

- **The container image and `make build-be` build the whole `cmd/api` package** instead of `main.go` alone. Since `ogoune rekey` moved into its own file, building the single file failed (`undefined: runRekey`), which stopped the release image from being built.

### Documentation

- **Status page branding guide.** The status pages guide now documents logo and favicon upload limits, primary color, every allowed `theme_overrides` key and value, custom domain DNS and SSL states, Umami analytics, display options, and the Community "Powered by Ogoune" attribution.

### Fixed

- **Probes could not be reached through a long poll or check private targets.** An empty probe poll was cut by the server's 15 s write timeout, so probes looked silent; the poll now outlives it. A probe can also check private targets with `OGOUNE_ALLOW_PRIVATE_TARGETS=true`.

### Added

- **Check a monitor from several locations.** Register probes (the `ogoune-agent probe` mode, outbound
  HTTPS only), pick per monitor which locations check it and how many must fail ("N of M"), and an
  incident opens only when enough locations agree. Silent or offline probes are never counted as
  failures and never hide one; you see "checks impaired" and get a feed notification. One incident
  and one alert per monitor, with the failing locations recorded in the timeline. Monitors you do not
  change behave exactly as before. See [Probes](nebula/self-host/probes.md).

- **Two-factor (TOTP) secrets are now encrypted at rest.** New enrolments are stored under the
  instance key (`APP_SECRET_KEY` or Vault) in the same versioned form as other secrets. Nothing
  breaks on upgrade: secrets stored by earlier releases keep working until `ogoune rekey` converts
  them, and `ogoune rekey --verify` proves none is left. If the key is unavailable, sign-in with an
  authenticator code is refused and the log says why (backup codes still work). Rolling back to an
  older release after conversion is not supported. See
  [Encryption keys & Vault](nebula/self-host/encryption-keys.md).

- **Keep the encryption key in HashiCorp Vault (opt-in).** Set `VAULT_ADDR`, a token and the KV v2
  path of a secret holding `data_key`, and Ogoune reads its key from Vault instead of
  `APP_SECRET_KEY`. The key is cached; if Vault is down the cached key keeps serving for a bounded
  time (`VAULT_KEY_STALE_MAX`, one hour by default) with warnings in the logs, then encryption
  operations stop rather than use a wrong key. Startup fails within 10 seconds, naming the faulty
  setting. New command `ogoune rekey` (`--dry-run`, `--verify`) moves existing encrypted values
  under the new key while Ogoune keeps running, and `--verify` proves none is left under the old
  one. The privacy erasure fingerprint now has its own key (`ERASURE_FINGERPRINT_KEY`), so changing
  the data key never makes erased people unrecognised. See
  [Encryption keys & Vault](nebula/self-host/encryption-keys.md).

- **PagerDuty notification channel (Events API v2).** Opens a PagerDuty alert when an incident is
  confirmed and resolves that same alert on recovery, using the incident ID as the de-duplication
  key. The alert carries the monitor name, type, target, start time and a link back to the incident.
  Per-channel severity (default critical) and region (US or EU); **Send test** opens and closes a
  labelled alert. Failures are retried for at most about 20 seconds, then recorded on the channel.
  Flapping, expiry, component and report notifications never page. The integration key is
  encrypted and never returned by the API. Available in the Community Edition.

### Changed

- **Encrypted values are now written in a versioned form** (`ogv1:<key id>:…`), also on a default
  install. Everything written by earlier releases is still read. **Older releases cannot read the
  new form:** back up the database before upgrading, upgrade every instance, and do not roll back.

### Fixed

- **Slack channels now actually send alerts.** A Slack channel could be created and saved, but no
  alert ever reached Slack (the dispatch had no Slack notifier, and the failure was only logged).
  Down, up, reminder, flapping and expiry alerts are now posted to the incoming webhook, with the
  monitor name, cause and target; names are escaped so a monitor cannot mention the whole channel.
- **A generic Webhook channel can be created again.** The UI offered it, but the API refused the
  type with "must be smtp, slack, or sms".
- **Send test on Slack and Webhook channels now posts a message.** It only validated the form
  before, so a mistyped URL looked fine until the first real incident. A refusal from Slack is
  shown with its reason; the webhook URL is never echoed.
- Webhook and Slack URLs must be absolute http(s) URLs; a typo is rejected when saving.

### Security

- **Slack and webhook URLs are no longer returned by the API.** An incoming-webhook URL carries
  its credential in the path, so anyone able to read a channel could post as it. Responses now
  carry `config.destination` (scheme and host only); the channel list shows that. Editing a
  channel and leaving the URL blank keeps the stored one, like the SMTP password.

### Changed

- **The webhook form no longer offers a method and custom headers.** They were saved and never
  used (Ogoune always POSTs, with no extra header), so a token put there was stored and never
  sent. The form now has an optional **signing secret**: when set, requests carry an
  `X-Ogoune-Signature` header (`sha256=` + HMAC-SHA256 of the body), a feature the backend already
  had but the UI never exposed. Existing channels keep working; their old method and headers are
  dropped the next time they are saved.
- Alerts to every channel type are built through one shared factory, so a channel type that can
  be saved can no longer be left without a notifier in one of the dispatch paths.
- Documentation: Discord, Google Chat and Teams are not native channels (they expect their own
  message format); the guides said a generic webhook worked for them.

### Removed

- **The `sms` notification channel type.** It could be created through the API but had no
  sender behind it, so an SMS channel never notified anyone. API clients that sent `type: "sms"`
  now get a validation error. An existing `sms` channel row is left in place and keeps failing to
  send, as it always did; delete it.

## [1.0.0-beta.9] - 2026-10-02

### Added

- **See and download the personal data an install holds about you.** Settings → Privacy lists
  every category — account, sessions (revoked ones included), API keys, incident updates you
  posted, notification channels whose configuration contains your address, report recipient and
  reports sent — with counts and links to where each is managed, and the categories that are not
  personal data. **Download my data** returns all of it as one JSON file after re-entering your
  password (and two-factor code when it is on), every time; a wrong answer leaves you signed in and
  is rate-limited like sign-in. The file holds no secret in usable form — API keys appear by prefix,
  channels by the name of the matching field. A channel configuration that cannot be decrypted is
  reported as "could not be checked", never skipped. Nothing is written: the feature only reads.
- **Erase a person's data on request.** Settings → Privacy → *Erase someone's data* serves an
  erasure request for an address that never had an account (a former colleague left on an email
  channel, the report recipient) or for a former account (left behind by changing `AUTH_EMAIL` or
  your profile email). A preview lists what will be removed, what is kept (incident updates stay
  published without an author) and what needs a manual review (undecryptable configurations,
  addresses inside URLs). Confirming takes the address typed again plus your password and
  two-factor code; a wrong value changes nothing and never signs you out. The erasure is all or
  nothing; it keeps a record holding a keyed fingerprint of the address, never the address.
  Your own account cannot be erased here.
- **Notification channels can be disabled.** A channel an erasure leaves with no recipient is
  disabled, not deleted: it sends nothing — alerts, reminders, escalations, reports, tests — and
  counts no failures, and the list shows why. Add a recipient, then **Enable** it
  (`POST /api/v1/notification-channels/{id}/enable`, refused while it has none). Channels expose
  `disabled_at` / `disabled_reason`. A monitor whose only linked channels are disabled falls back
  to component or default channels, as if it had none. **Do not downgrade below this release after
  an erasure:** older versions would send to disabled channels again.

### Changed

- **The upgrade gate also restores a database written by v1.0.0-beta.8** (SQLite and PostgreSQL);
  it is the first fixture that crosses a migration since the gate exists (0037).
- **The search palette no longer ships a fuzzy-search library.** Real queries have gone to the
  backend search endpoint since beta; the browser kept `fuse.js` only for one-character queries and
  as a fallback when the endpoint is unreachable. Both now use a plain case-insensitive match,
  ranked name-prefix, then name, then target — fuzzy matching over a few dozen local items never
  justified the dependency. Typo tolerance is lost in that fallback only.

### Fixed

- **The API reference listed the privacy endpoints under a doubled prefix** (`/api/v1/v1/me/privacy`).
  They are documented where they are served, `/api/v1/me/privacy`.
- **A mistyped current password no longer signs you out.** Changing your password, resetting it,
  or turning off two-factor authentication with a wrong current password answered "unauthorised",
  which the interface reads as an expired session: it signed you out mid-typo. These now answer as
  a validation error, shown next to the field; you stay signed in and can try again.
- **Two-factor backup codes now actually work.** The 10 codes shown when two-factor is turned on
  were never saved, so none of them was accepted anywhere. They are now stored (as hashes only,
  never in clear) and each one is accepted once in place of the authenticator code — at sign-in and
  when re-entering your password to download your data. A code is spent the moment it is used;
  setting up two-factor again replaces the whole set, and turning two-factor off deletes it.
  **Codes from a setup done before this release were never stored and will not work:** to get a
  working set, turn two-factor off (Settings → Security, with a current authenticator code) and
  turn it on again, then save the new codes. New codes look like `xxxx-xxxx-xxxx`; case, spaces
  and dashes do not matter when typing one.

## [1.0.0-beta.8] - 2026-10-01

### Added

- **The upgrade guide and the compatibility contract.** `/self-host/upgrading` (backup, order,
  what is guaranteed, rollback, per-version notes) and `/self-host/compatibility` (what semver
  covers — the v1 API, the agent wire protocol, configuration, the database as an upgrade path,
  platforms — and what it does not).
- **Upgrades are tested against real databases.** Every build restores databases written by
  v1.0.0-beta.4 and v1.0.0-beta.7, on SQLite and PostgreSQL, runs its migrations, and fails unless
  every pre-existing row survives byte-for-byte.

### Security

- **Rich text accepts `<input>` only as a read-only checkbox.** Incident updates and the public
  status timeline allowed any `<input>` element, needed for task lists. Any other kind is now
  dropped. No known abuse — field names and values were never allowed — but a public page should
  not render form fields. The three copies of the sanitizer are now one.

### Changed

- The most complex functions in the repository, monitoring, incident and authentication code are
  split up with no behaviour change. `make sonar` runs the SonarQube gate locally, versioned by
  release.

## [1.0.0-beta.7] - 2026-09-13

### Added

- **The agent says what it can see.** Kernel-event capture is best-effort and often
  unavailable — a containerised agent usually cannot read the kernel log, and most machines
  ship with segfault reporting off — and until now the only trace was one log line at startup.
  Nobody could tell *"this host had no out-of-memory kills"* from *"this host could never have
  reported one"*. The agent now checks, before every report, whether it can read the kernel
  log, the cgroup out-of-memory counter, and whether segfault capture is usable, and declares
  the result. The host page shows it in words: *Out-of-memory kills: detected, without the
  process name* for a container; *Segfault capture: unavailable — the kernel is not reporting
  userspace faults*, with the one-line `sysctl` that enables it, for a native install. A change
  on the machine shows within one interval, no restart. Each incident freezes the host's
  declaration when it opens, so a postmortem's "no kernel events" reads as evidence or as a
  blind spot — and stays that way when the host changes later. The container remains the
  recommended install; segfault capture is explicitly best-effort. Older agents show *not
  reported* until upgraded; incidents from before this read *not known*, permanently. The wire
  protocol version did not change: old agents and old backends interoperate as before.

### Fixed

- **An incident now remembers the machine it happened on.** The host context, the causal
  sentence and the kernel events beneath it were resolved through the monitor's *current* host,
  so moving a monitor to another machine rewrote the history of every incident it ever had, and a
  deleted host erased that context outright. Each new incident records its machine — or the
  absence of one — at the moment it opens, and reads from that record afterwards. The fix is
  **forward-only**: incidents from before it have nothing recorded and cannot be repaired. They
  keep showing the monitor's current machine, now with a visible marker saying so, and the API
  reports `host_link.source` as `recorded` or `inferred` so anyone grouping incidents by machine
  can tell the two apart.
- **A database-health test failed on the machine rather than on the code.** It asserted that 25 of
  25 checks against a containerised PostgreSQL succeed within a 40 ms deadline — but that deadline
  does double duty, bounding the connection as well as the health allowance it was meant to
  squeeze under the floor. Under CI load a connection sometimes missed it, the check reported down
  for that reason, and the test blamed health collection. It now asserts the property instead: a
  check that connected is up and carries no health, and a check that failed did so because of the
  connection. A test that fails on the machine teaches people to ignore it.

### Changed

- **The agent reports one entry per filesystem instead of one per mount point.** A mount table is
  not a list of disks: a btrfs root with subvolumes, a ZFS pool, a Docker or Kubernetes node with
  overlay layers, any bind mount — each produces many mounts backed by one filesystem, all
  reporting the same capacity. A development VM measured here had 486 mounts over 18 devices, 434
  of them on a single disk, every one answering "188G, 145G used, 77%". That machine now reports
  **3 entries instead of 436**.
  It was costing three things: a host page nobody could read, a stored sample per interval carrying
  hundreds of identical rows, and one `statfs` syscall per mount every ten seconds — 442 of them,
  to learn the same three numbers. Grouping happens before the usage lookup, so the syscalls go
  too, not just the duplicate rows.
  The entry keeps the shallowest mount path as its name, so it reads as `/` rather than
  `/opt/vendor/data/subvol`. A host with more than 32 distinct filesystems reports the 32 fullest —
  the ones somebody will be paged about — and logs that it did rather than truncating quietly.
- **`release.yml` runs its actions on Node 24.** `setup-go`, `setup-qemu-action` and
  `action-gh-release` were on majors GitHub had started forcing onto Node 24 with a warning; the
  day the forcing stops, the release stops publishing. Each is on the major that declares Node 24.
- **The test job gives each package 300 s, and has a 15-minute ceiling.** The repository package
  took 117.9 s on a green run and timed out at 120 on the next; the limit was being met by luck.

## [1.0.0-beta.6] - 2026-09-10

### Added

- **Kernel-event capture is verified against a real kernel in CI.** Every other test exercises the
  classifier against strings and the collector against a fake source — which is exactly how a
  blocking read on `/dev/kmsg` shipped: it stopped the agent streaming metrics on every host where
  the kernel log was readable, and nothing could see it, because in a container the open fails and
  there is no source left to block on.
  A GitHub runner is a virtual machine, so it has the kernel log a container does not. The new job
  reads it, injects real kernel records and reads them back, and produces a genuine out-of-memory
  kill through a memory-limited cgroup. It also pins the property that makes a package upgrade
  safe: a freshly opened reader must not replay anything logged before it started.
  The suite skips on a machine without a readable kernel log, so `make test-agent-kernel` is quiet
  locally — but CI sets `OGOUNE_REQUIRE_KERNEL_CAPTURE`, which turns a skip into a failure, and the
  job additionally refuses to pass unless the assertions actually ran. A runner image change cannot
  quietly stop verifying anything while the badge stays green.
  Confirmed to catch the original defect: with the blocking read restored, it fails in four seconds
  saying so.

### Fixed

- **`make ci-local` could not pass, whatever you did.** Two of its gates failed on a clean tree, so
  the command that exists to catch CI breaks before pushing carried no information: you could not
  tell "I broke something" from "it is the usual noise".
  `make lint-openapi` failed because `.spectral.yaml` sat at the repository root while Spectral
  resolves `extends` relative to the ruleset file — it looked for `@stoplight/spectral-owasp-ruleset`
  in a `node_modules` that only exists under `web/`. The ruleset now lives beside the tooling that
  provides it.
  The OpenAPI drift guard failed because it regenerates the contract and diffs it, and swag's YAML
  writer iterates a map where its JSON encoder sorts: two lines of the `LiveStats` schema changed
  position on roughly a third of runs. The YAML is now derived from the JSON through a document-order
  conversion, so the same input always produces the same bytes — asserted over 50 iterations in a
  test, and over eight full regenerations by hand.
  `api/openapi/v1.yaml` and the generated frontend types are reordered once as a result. Both are
  semantically identical to before: verified by parsing, and the types are the same lines in a
  different order.

- **The migrator executed `.down.sql` files forward.** Undo scripts were loaded with everything
  else and run as migrations. It survived only because `.down.sql` sorts before `.up.sql` and the
  statements are all `IF EXISTS` — the drop hit a table that did not exist yet, then the up created
  it. Nothing guaranteed that order, and `schema_migrations` recorded the name of a down file as
  the applied migration for 19 of 34 rows on a fresh database. Down files are now never executed;
  they stay as documentation of the inverse, kept paired by the drift check.
- **Two migrations could share a version number, and the second would never run.** Applied state
  is keyed on the four-digit prefix alone, so a duplicate is indistinguishable from an already
  applied migration — silently skipped forever, and only on installs that upgrade rather than start
  fresh. Startup now refuses a duplicate with the file names and the remedy, and
  `make migrations-drift-check` catches it first. `0026_report_settings` — which shared its number
  with `0026_report_history` — is renumbered to `0034`; every statement in it is `IF NOT EXISTS`,
  so it re-applies as a no-op on existing databases.
- **`make migrations-drift-check` was inspecting 15 of 55 migration files.** Its filename pattern
  could not match a name containing a dot, so every `NNNN_name.up.sql` — 40 files, including all
  recent work — was skipped, and the guard reported success on a quarter of the tree. It now sees
  every migration the migrator executes. No drift was hiding in the files it had been missing.

- **Two compiled binaries were tracked in git** — a 9 MB macOS `agent` and an 8 MB Windows
  `agent.exe`, both committed by accident: `go build ./cmd/agent` writes `./agent` into the working
  directory, under the package's name. Removed, and `.gitignore` now names every binary a bare
  `go build` of this repo's commands can drop at the root.
  A list only stops the artifacts someone thought to name, so `scripts/check-no-binaries.sh` checks
  what is actually tracked and fails on anything compiled. It runs in CI and as the first step of
  `make ci-local`, before the slow gates, so the answer arrives in a second rather than after the
  test suite.

## [1.0.0-beta.5] - 2026-09-10

### Added

- **The causal narrative on incidents (WI-3)** — an incident whose host's kernel reported something
  in the same few minutes now says so in one sentence, at the top of the page and in the
  notification: *"HTTP check failed: 502 Bad Gateway at 14:03:00. The kernel OOM-killed postgres
  (pid 4711) on web-01 at 14:02:47, 13 seconds earlier."* The events behind it are listed beneath,
  so the claim can be checked rather than taken.
  The rule is **a time window and nothing else** — the same window the host context already uses.
  No scoring, no ranking, no model. A storm produces one sentence: it names one event and counts
  the others, keeping "reported 37 times" and "3 other events" apart because they answer different
  questions. An event kind this version cannot phrase is still listed and still counted, but never
  named — the kind set is open and carries agent-supplied text, which must not choose the wording
  of an alert.
  The wording may read as an explanation; **the data model records only co-occurrence**. There is
  no cause identifier, no score, no confidence, no probability, in the API or anywhere else — and
  nothing is stored at all: the sentence is recomputed from the incident and the events on every
  read. Improving the wording improves every past incident, with no backfill, because there is
  nothing to backfill. **No migration, no new table, no new column, no new setting.**
  An alert never waits for a correlation and never gets a sequel. Events reach Ogoune on the
  agent's own schedule, so one that truly preceded a failure can arrive just after the alert went
  out; when that happens the incident page carries the sentence and the alert does not. That is the
  intended behaviour — your alerts are not delayed, and you are not woken twice to be told why.
  An incident whose monitor has no host attached — the common case — costs **zero** extra queries.
- **Kernel events from the host agent (WI-2)** — the agent now reports out-of-memory kills and
  segmentation faults alongside its metrics, and they appear on the host's page timestamped when
  the kernel reported them. That lets an operator line a kill up against an incident and see that
  a service did not merely fail but failed *because* the kernel killed the process behind it.
  **No eBPF, no kernel module, no extra capability**: two files the operating system already
  publishes, `/dev/kmsg` and the cgroup v2 memory accounting.
  Capture is often unavailable — a container usually cannot read the kernel log without
  `--privileged`, and a container is the first deployment the documentation describes. That path
  is the normal one rather than a failure: the agent says so **once** at startup, metrics stream
  exactly as before, and the cgroup source frequently catches out-of-memory kills anyway.
  A storm is one entry, not two hundred: reports are aggregated per kind per collection interval
  with a count and a bounded list of the distinct processes affected, and a list that had to be
  truncated says so rather than passing itself off as complete.
  Only classified fields are stored — kind, time, process, pid, cgroup. **The raw kernel line is
  never kept**: `/dev/kmsg` carries every subsystem's output in formats that change between kernel
  versions, and storing it would mean holding content nobody has examined.
  Restarting the agent changes nothing: both readers start from the present, so a package upgrade
  does not replay old kills as if they had just happened. Events occurring while the agent is down
  are lost, deliberately — a missing event beats a fabricated one.
  Events are kept for `HOST_EVENTS_RETENTION_DAYS` days (90 by default) and are never thinned,
  unlike metrics.


- **Database health on Postgres and MySQL monitors (WI-4)** — a protocol monitor pointed at
  PostgreSQL or MySQL already opened an authenticated session, pinged it and threw it away. It
  now asks the server how it is doing on that same connection and shows the answer: active
  connections against the configured maximum, the age of the longest running query, and
  replication lag. **Nothing is required on the monitored database** — no extension, no restart,
  no configuration change, no extra credential field.
  The first signal is the one that earns its place: it lets an operator watch connection
  saturation climb *before* the database starts refusing connections, and it needs no grant at
  all. Query age and replication lag do; without the grant they are **absent, never estimated**.
  That distinction is the point — on PostgreSQL a role without `pg_read_all_stats` still sees
  other sessions' rows with the timing columns withheld, so a naive reading would report the
  monitor's own session age as the database's longest running query: plausible, wrong, and
  impossible for an operator to spot.
  Only the *duration* of the longest query is read; the statement text is never queried, stored
  or displayed. Replication lag is sourced from whichever side of replication is being monitored,
  and a database with no replication reports absence rather than `0`, which would claim it is
  perfectly in sync.
  Whatever a failing check had collected is frozen onto the incident it opens. The monitor page
  shows the current figures and they move; the incident shows what they were when it broke and
  they never change, even once the database recovers.
  Supported on PostgreSQL 12+ and MySQL 8.0+; older servers keep working as monitors with the
  enrichment skipped, reported distinctly from a missing grant because the two need different
  fixes. `ogoune_database_health_skipped_total` counts every skip by reason
  (`deadline`, `privilege`, `unsupported_version`, `no_fields`), so a silently degraded
  collection is visible rather than invisible.
  Collection runs under its own bounded time allowance — a quarter of the monitor's configured
  timeout, capped — rather than sharing the check's deadline. A saturated database answers
  introspection slowly, and that is exactly the condition this feature exists to reveal: it must
  never be the reason a slow database gets reported as a down one.


- **Host context on incidents (Flash Correlation v0, WI-1)** — when an incident opens on a
  monitor attached to a host, the incident page now shows what that machine was doing around
  the failure: peak CPU, peak memory, the busiest mount, and how many samples the figures
  came from. Nothing new is collected — the agent already streams these metrics, and
  `resources.host_id` already links a monitor to a host, so this is a read-side aggregate over
  data that was already there. The API gains one additive, nullable `host_context` object on
  `GET /api/v1/incidents/{id}`; every existing field keeps its name, type and nullability.
  The block disappears entirely when there is nothing to show — no host attached, no samples,
  out of retention, or a failed lookup — and none of those can fail the request.
  Figures carry a **resolution marker**: `full` while every sample is at the agent's native
  rate, `reduced` once retention has thinned them to one per minute, in which case the
  interface presents them as minute-level rather than as exact peaks. The marker is derived
  from the configured retention window, never from the samples themselves — the agent's
  interval is configurable, so a host reporting once a minute natively would otherwise be
  mislabelled as degraded while its data is intact.
  `ogoune_incident_host_context_absent_total` counts why a context could not be produced
  (`no_samples`, `out_of_retention`, `lookup_error`), so a silently broken correlation is
  visible rather than invisible.
  Measured cost: incident detail p95 goes from ~0.57 ms to ~0.98 ms when a host is attached,
  and is unchanged when none is. The aggregate is a single round trip -- the peaks are computed
  by the database with window functions and the disk documents ride back on the same rows.

### Changed

- **Host metrics are kept longer by default (ADR 0011)** — `HOST_METRICS_RAW_WINDOW` moves
  from `48h` to `168h` and `HOST_METRICS_RETENTION_DAYS` from `7` to `30`. Incident host
  context is only exact inside the raw window, so the old defaults would have made the
  feature above understate peaks after two days and lose them entirely after a week —
  precisely when a post-mortem needs them. Budget roughly 20 MB per host at the agent's
  default 10-second interval; both knobs remain configurable and **existing `.env` files are
  untouched**, so an installation that pinned the old values keeps the old behaviour.

- **Release image build ~5x faster** — `Dockerfile` and `Dockerfile.agent` builder stages now
  pin to `--platform=$BUILDPLATFORM` and cross-compile Go via `$TARGETOS`/`$TARGETARCH` instead
  of running under QEMU emulation for the `arm64` target. The frontend build runs once (its
  output is arch-independent) instead of twice. The release workflow's two `docker/build-push`
  steps also set `provenance: false`. Multi-arch release build drops from ~28min toward a few
  minutes; images and layout are unchanged.

- **Host agent is Linux-only, stated and enforced** — the agent's packaging is systemd-based and
  the fleet it targets is Linux, so macOS (no launchd story) and Windows (no service wrapper, and
  untestable for us) are out of scope. `roadmap.md` claimed a "cross-platform (Linux, macOS,
  Windows)" agent; it now says Linux amd64 + arm64 and gives the reason. Nothing changes in the
  release pipeline — it already built `linux/amd64,linux/arm64` only, for both the image and the
  release binaries. The one place a non-Linux binary could still appear was `make build-agent` run
  on a macOS dev machine; it now pins `CGO_ENABLED=0 GOOS=linux` (host `GOARCH`), so the output is
  always a static Linux binary meant for a container/VM. `cmd/agent/README.md` and
  `nebula/self-host/agent.md` say so.

- **H3 observability track re-ordered (WI-0)** — `roadmap.md` now matches the approved execution
  directive. The eBPF entry is no longer a prerequisite of Flash Correlation: **Flash Correlation
  (host metrics + kernel events)** stays in H3 and ships without a line of BPF — the agent already
  streams host metrics, and OOMKills/segfaults come from plain `/dev/kmsg` and cgroup v2
  `memory.events` reads — while **Flash Correlation — eBPF depth** (syscall latency, TCP
  retransmits, packet drops) moves to H4. The roadmap also no longer claims the backend queries the
  agent through the tunnel: the tunnel is outbound and write-only by design, so correlation is a
  backend-side join over pushed data. **Database query performance** is split in two: **Database
  health checks** (connection saturation, replication lag, longest running query, on the session the
  protocol checks already open) stays in H3, and per-query **Slow query analysis** moves to H4 as
  exploratory — `pg_stat_statements` needs `shared_preload_libraries` and therefore a server
  restart, and per-query analysis sits against the APM boundary this roadmap declares out of scope.
  Two stale references fixed in passing: the agent ships in Go, not Zig, and
  `nebula/self-host/agent.md` is now stated as the source of truth for platform support, with
  Linux-only recorded as a settled decision rather than a temporary limitation.

### Fixed

- **The agent stopped streaming metrics on any host where it could read the kernel log.** Introduced
  by this release's own agent work and caught before publication, so no released version carried it.
  Draining
  `/dev/kmsg` used a blocking read on the metrics path, so on a machine where the log was actually
  readable — a native systemd install running as root, the documented option B — the collector
  parked on the first quiet interval and never sent another frame. The host simply went offline,
  with no error anywhere. The read is non-blocking now (raw `O_NONBLOCK` descriptor, record at a
  time), and kernel-event capture is additionally bounded by a deadline, so a future mistake of the
  same shape costs an interval's events instead of the monitoring the operator relies on.
  Invisible in CI and in containers, where opening the kernel log fails and there is nothing to
  block on. Found by running the agent on a real Linux host.
- **The backend closed every agent connection from a host with many mounted filesystems.** The
  WebSocket read limit was left at the library default of 32 KiB while a metrics frame carries one
  entry per mount, so a machine with a few hundred filesystems — an ordinary container or
  Kubernetes node — had every frame refused. The agent reconnected each interval forever, the host
  never came online, and nothing logged why. The limit is now explicit, and a stream that ends for
  any reason other than a clean disconnect says so.
- **Segmentation faults were never captured on arm64.** That kernel reports `potentially unexpected
  fatal signal 11` where x86 reports `segfault at …`, and the classifier only knew the x86 form.
  Both are recognised now. Note that most distributions also ship `debug.exception-trace=0`, which
  suppresses the line entirely — documented in the agent guide.
- **One out-of-memory kill was reported as several.** The kernel writes two log lines for a cgroup
  kill and increments the cgroup counter the agent also reads, and the three were added together —
  an operator saw "reported 3 times" for one dead process. The readers are reconciled now: distinct
  process ids on one side, anonymous counter reports on the other, and the larger of the two wins,
  so records lost to kernel-log overwrite still surface at their true count.
- **The causal narrative mixed time zones.** An incident's start carries the server's local zone
  while a kernel event's is stored in UTC, so one sentence could read "11:19:04 GMT … 11:17:35
  UTC". Both are rendered in UTC now — the two timestamps exist to be compared, and on a server
  away from UTC the stated gap would not have followed from the printed times.

- **Documentation drift after the root→v1 convergence** — `CLAUDE.md` still described the
  legacy root API migration as "opportunistic, domain by domain" although specs 085 + 086
  finished it (the duplicated root handlers are deleted and the SPA is repointed); it now
  states what is done and enumerates the non-versioned groups that legitimately remain
  (`/auth`, `/account`, `/me/*`, `/escalation-policies`, `/maintenances`, `/stats`, status
  page settings, public surfaces). Its speckit footer no longer pins a shipped feature plan.
- **Edition-gating claim corrected** — `CLAUDE.md` and `nebula/enterprise/index.md` both said
  the licence "does not gate behavior yet". It gates one thing: `license.PoweredByRequired()`
  drives the "Powered by Ogoune" attribution on the public status page
  (`GET /api/config/runtime` → `PublicPageFooter.vue`) and the `x-ogoune-license` meta tag in
  the static status build.
- **`roadmap.md` white-label line** — status page branding (light/dark logo, primary colour,
  theme overrides) has shipped and is now checked. The line previously advertised hiding the
  "Powered by Ogoune" attribution as a *Community Edition* item, which contradicts the code:
  Community always keeps the attribution, suppression is the Enterprise "White-label — strict"
  lever. Roadmap date refreshed to the current release.

### Security

- **`POST /auth/initialize-password` accepted any known email address.** The endpoint is
  unauthenticated by design — it is how an account that has never had a password sets its first one
  — but it verified nothing beyond the address existing, so it would overwrite any account's
  password and return a valid session token for it. It is now refused for accounts that already
  have a password, with a response that does not distinguish an unknown address from a refused one.
  The first-login flow is unchanged.

### Known limitations

- The monitor-to-host link is resolved when an incident is **viewed**, not frozen when it
  opened. Re-attaching a monitor to a different host therefore changes what its past
  incidents display. Documented in `nebula/self-host/agent.md`; freezing it would require
  snapshotting the context at incident resolution, which ADR 0011 records as deferred.

## [1.0.0-beta.4] - 2026-08-03

### Fixed

- **`useNotificationChannels` spec type errors** — `web/src/composables/__tests__/useNotificationChannels.spec.ts`
  passed a bare `{}` for `NotificationConfig` in two call sites, failing `vue-tsc --build` in the
  release image build (`v1.0.0-beta.3`'s Docker build never completed). Cast to `SlackConfig`,
  matching the `type: 'slack'` fixtures. Pre-existing since spec 086 US3 (PR #59), unrelated to
  the `nebula/` docs work in beta.3.

## [1.0.0-beta.3] - 2026-08-03

### Added

- **Public docs coverage for previously-undocumented shipped features (`nebula/`)** — new
  narrative guide pages for status pages, dashboards, scheduled reports, tags & components,
  maintenance windows, API keys & 2FA, bulk YAML import/export, and Prometheus observability
  (`/metrics` + the Grafana dashboard / alert-rules endpoints). Every page is grounded directly
  in the v1 API and Go source rather than roadmap prose. Closes most of the gap between what's
  shipped and what's publicly documented.
- **Mermaid diagrams in `nebula/`** — `vitepress-plugin-mermaid` wired into the VitePress build;
  `guide/incidents.md` gets a state-diagram of the incident lifecycle.

### Changed

- **`guide/monitor-types.md` rewritten** — was a six-row stub table; now includes real config
  examples per type, including the previously-undocumented Heartbeat/Push, SSL/domain expiry,
  and Protocol-with-auth (Redis/MySQL/PostgreSQL) variants.
- **`enterprise/index.md` corrected** — no longer misdescribes PostgreSQL + Redis as an EE
  differentiator (it's Community Edition, see `self-host/production.md`); now lists the actual
  EE scope (team management, SSO/SAML, multi-tenancy, SOC 2 audit logs, dedicated support) with
  an honest note that most of it is still on the roadmap, not shipped.
- **`roadmap.md` drift fixed** — scheduled reports and the host agent were marked `[ ]` Planned
  despite already being shipped; dashboards, YAML bulk import/export, announcements, and the
  search endpoint were shipped but missing from the document entirely. All corrected against
  CHANGELOG/git history.

### Fixed

- **`nebula/` dev server startup** — `vitepress-plugin-mermaid`'s hardcoded `optimizeDeps.include`
  list doesn't resolve under pnpm's strict linking (and lists `debug`, which current mermaid no
  longer even depends on). Added `nebula/.npmrc` hoist pattern for the real transitive deps and
  an explicit `debug` devDependency for the stale one.

## [1.0.0-beta.2] - 2026-08-03

### Changed

- **⌘K command palette now searches server-side (spec 084 frontend swap)** — the palette
  queries `GET /api/v1/search` (debounced 150 ms) once a query reaches 2 characters, so it
  finds monitors and incidents beyond the in-memory store window (historical incidents,
  monitors not yet loaded). Empty and single-character queries still filter the local corpus
  instantly, and if the endpoint is unreachable the palette **falls back to the local Fuse
  search** — no loss of function offline. Result routing uses the contract's `deep_link`
  paths, which also fixes a stale incident route (`{name:'Incident'}` → `/incidents/{id}`).
  `fuse.js` stays in the bundle as the fallback engine (removal deferred to post-prod
  validation).
- **Components moved to `/api/v1/components` (spec 086, US4)** — the frontend now manages
  components (logical groupings of monitors with a rolled-up status) through the versioned API.
  The v1 component handler was **rebuilt on `ComponentService`** — it previously bypassed the
  service and talked to the repository directly, so it lacked every piece of component logic.
  It now returns the rich shape the UI needs (derived `status`, `impacted_resources`, attached
  `resources`, `grouping_window_seconds`, timestamps) and recovers the behavior the root API had:
  resource membership on create (`resource_ids`, at least one required), grouping-window
  validation, the delete guard (a component with resources still attached can't be deleted →
  409), and the bulk assign/remove endpoints. Added `PATCH /{id}` alongside `PUT`. The root
  component handler + routes are deleted. **Final domain of the Phase-3 root→v1 convergence —
  the duplicated non-versioned root API for resources/incidents/tags/notifications/components is
  now fully gone.**
- **Notification channels moved to `/api/v1/*` (spec 086, US3)** — channel config, the
  channel test flows, and the notification stats counters now go through the versioned API
  (`notificationChannelService.ts` + `notificationStatsService.ts`; the in-app feed was already
  v1 and is untouched). The v1 channel response was corrected to the full shape the UI needs —
  `name` restored, the bogus duplicate `is_enabled` removed, telemetry (`last_sent_at`,
  `last_failure_at`, `failures_24h`) added — while **masking secrets** (`password`/`auth_token`/
  `token`/`account_sid`/`secret`) that the root API previously returned in cleartext. Update now
  **preserves omitted secrets** (editing a channel without re-typing its password keeps the stored
  one); the channel form makes secrets optional on edit ("leave blank to keep current"). New v1
  endpoints: `POST /{id}/test`, `POST /test-config`, `GET /notifications/stats`, and `PATCH /{id}`.
  The root notification handler + routes are deleted. Third domain of the Phase-3 convergence.
- **Incidents domain moved to `/api/v1/incidents` (spec 086, US2)** — the frontend now reads
  incidents (list + rich detail) and manages the status-update timeline through the versioned
  API. The v1 `IncidentResponse` became a superset carrying the rich detail fields the UI
  renders (`resource_id`, embedded `resource`, `details`, `event_steps`, `diagnostics`,
  `updated_at`) alongside the v1-native `monitor_id`/`status`, so the frontend `Incident` type
  is unchanged; the v1 list now hydrates `resource` (so list search/filter by monitor name/type
  keeps working). New v1 endpoints: `GET /{id}/event-steps` and the incident-updates timeline
  (`GET`/`POST /{id}/updates`, `PATCH`/`DELETE /{id}/updates/{updateID}`, writes read/write-scoped).
  The two frozen root incident handlers, their routes, and their `NewRouter` params are deleted.
  Per-resource incident lists now filter server-side via `monitor_id` (the old root `resource_id`
  param was dead). Second domain of the Phase-3 root→v1 convergence.
- **Tags domain moved to `/api/v1/tags` (spec 086, US1)** — the frontend now reads/writes
  tags through the versioned API (`tagService.ts` walks the paginated `{data,meta}` list and
  unwraps the envelope); the v1 `TagResponse` gained `updated_at` and a `PATCH /api/v1/tags/{id}`
  alias (matching the frontend's partial-edit verb). The frozen root `/api/tags` handler,
  its routes, its `NewRouter` param, and the dead root tag DTO are deleted. First domain of the
  Phase-3 root→v1 convergence (mirrors spec 085); `TagService` is shared, so behavior is identical.
- **v1 monitors return the rich resource shape (spec 085, Phase 2a)** — `/api/v1/monitors`
  List/Get/Create/Update/PATCH/Pause/Resume now return the same enriched `ResourceResponse`
  the root `/api/resources` returns (tags as objects, `last_checked`, `uptime_7d`,
  `incident_count_30d`, `response_times`, `expiry_status`, `waiting`, SSL/domain
  days-remaining, all monitor-type fields) and accept the full create/update payloads (no
  dropped fields), reusing the root's mapping + service. This supersedes the thin
  `MonitorResponse` for CRUD (kept only for the monitor↔host link endpoints). Prerequisite
  for the frontend repoint + root-handler deletion (Phase 2b, still pending). Contract
  change is safe: beta, and the SPA is the only v1 consumer.
- **Frontend repointed to `/api/v1/monitors` (spec 085, Phase 2b)** — `resourceService.ts`
  now calls the versioned endpoints (list walks the paginated `page`/`per_page` response,
  unwrapping the `{data}` envelope). The `Resource` type and its ~25 consumers are
  unchanged — the v1 rich shape is field-identical, so no mapping layer was needed. This
  makes `/api/v1/monitors` the single source of truth for the resources domain.

### Removed

- **Broken "Resolve incident" button removed (spec 086, US2)** — the button called
  `PATCH /incidents/{id}/resolve`, an endpoint that never existed (it 404'd on every click).
  Incidents still auto-resolve when the monitor recovers; the dead client call, store action,
  and UI control are gone.
- **Root `/api/resources` handler + routes deleted (spec 085, Phase 2b)** — the frozen
  non-versioned `resource_handler.go` (+ its tests), the `r.Route("/resources", …)` block,
  and the `resourceHandler` parameter of `NewRouter` are gone now that the SPA reads from
  `/api/v1/monitors`. No external consumer existed; the resource-credential routes remain
  available under `/api/v1/monitors/{id}/credentials*`.

### Added

- **Monitors API parity with the root resources API (spec 085, Phase 1)** — additive
  endpoints on `/api/v1/monitors` so the versioned API can become the single source of
  truth: `GET /{id}/live` (live snapshot), `GET /{id}/uptime-stats`, `POST /{id}/tags`
  + `DELETE /{id}/tags/{tagID}` (204), `PATCH /{id}` (partial update; `PUT` retained), and
  the resource-credential routes re-mounted under `/api/v1/monitors/{id}/credentials*`. All
  reuse the existing services (no new logic, no migration); writes are read/write-scoped.
  The frontend repoint + root-handler deletion (Phase 2) is a deferred follow-up.
- **Server-side search endpoint (spec 084)** — `GET /api/v1/search?q=&limit=&categories=`
  powering the ⌘K command palette beyond the client-side (in-memory) window. Aggregates
  case-insensitive substring/prefix matches across monitors (name/target), incidents
  (cause), and app pages, returns a ranked, capped result set
  (`{results,total,query_duration_ms}`). Read-only (any valid credential), dual-dialect
  (SQLite + Postgres via the portable `LOWER() LIKE LOWER() ESCAPE` dynquery predicate,
  injection-safe), no pagination, no new migration.

---

## [1.0.0-beta] - 2026-08-02

First public release of Ogoune — uptime monitoring that **confirms failures
before alerting** (N consecutive failures required before an incident is
raised). Distributed under the Open Core model: Community Edition (Apache 2.0,
SQLite + TimingWheel) and Enterprise Edition (`LicenseRef-Ogoune-EE`, Postgres
+ Redis/Asynq).

This beta consolidates all pre-release development, including the completed
sqlc migration (specs 041–052) that made sqlc the sole data layer. See
[ADR 0003](docs/adrs/0003-sqlc-replaces-gorm.md) for the decision record and
lessons learned.

Beta scope: the public HTTP API (`/api/v1/*`) is considered stable. Please
report issues on the
[GitHub Discussions](https://github.com/denisakp/ogoune/discussions) thread
linked in the release notes.

### Added

- **Monitor types** — HTTP, TCP, DNS, ICMP, Keyword/content, and application
  Protocol checks.
- **Confirmation window** — incidents are only raised after N consecutive
  failed checks, eliminating false alerts from transient blips.
- **Incident lifecycle** — detection, confirmation, flap detection, alert
  grouping, and resolution, with per-step event history.
- **Multi-channel notifications** — SMTP, Slack, Discord, Google Chat, Teams,
  and generic webhooks. Channel credentials encrypted at rest (AES-256-GCM).
- **Status pages, monthly reports, and YAML bulk import/export** for
  resources.
- **Keyword / content check monitor** — HTTP GET that verifies the response
  body contains (`contains`) or does not contain (`not_contains`) a literal
  string, catching content failures behind an HTTP 200. Reads at most 512 KB of
  the body (`body_truncated` flag set beyond the cap). Failure diagnostics
  (`keyword`, `keyword_mode`, `keyword_found`) surface in the incident detail
  view and in enriched alert emails / webhook payloads.
- **DB migration `0011_keyword_fields`** — additive nullable columns on
  `resources` and `incident_diagnostics` for both SQLite and PostgreSQL.
- **Agent device monitoring — backend foundation (spec 079)** — a first-class
  **Host** domain plus authenticated agent metrics ingestion. New operator
  endpoints under `/api/v1/hosts` (register / list / get / delete, credential
  rotate & revoke, metric history) and a `POST/DELETE /api/v1/monitors/{id}/host`
  link. Agents stream CPU / memory / per-mount disk / network samples over a
  WebSocket at `/api/v1/agent/stream`, authenticated by a per-host `ag_live_…`
  bearer credential (hashed at rest, shown once). Bounded relational time-series
  with a daily retention job (decimate beyond 48h to ≤1/min, purge beyond 7d) in
  both TimingWheel and Asynq modes. DB migration `0028_hosts` adds `hosts`,
  `host_credentials`, `host_metrics`, and a nullable `resources.host_id`. The
  agent is strictly optional — no core monitoring path depends on a host. The
  agent binary and UI are separate, forthcoming chantiers.
- **Host agent binary (spec 080)** — `cmd/agent`, the Go daemon installed on a
  monitored Linux host. Collects OS, CPU %, memory %, per-mount disk %, and
  network counters via gopsutil and streams them to `/api/v1/agent/stream` every
  ~10s, authenticated by the host's `ag_live_…` credential. Config from
  `/etc/ogoune/agent.cfg` (env-style `KEY=value`) with env/flag overrides; a
  systemd unit is provided (`packaging/agent/`). Fail-safe: reconnects with
  exponential back-off, and on a revoked credential slows to a capped (~5 min)
  infinite back-off so it self-heals when the credential is re-validated — never
  crashing the host, never tight-looping. The agent↔backend frame is a single
  shared contract (`pkg/agentwire`, carrying `schema_version`) imported by both
  sides so they cannot drift; the 079 ingestion handler adopts it
  backward-compatibly (a frame with no `schema_version` is treated as v1).
- **Hosts UI (spec 081)** — the operator frontend for agent device monitoring. A
  **Hosts** nav section, a list page (online/offline,
  live CPU/memory/disk, hosted-service count, last-seen; trouble-first sort), a
  detail page (identity + install helper, CPU/memory/per-mount-disk/network graphs
  over 1h/6h/24h/7d, and the linked-monitors list), an in-app register/onboard flow
  that shows the `ag_live_…` credential once plus rotate/revoke/delete, and a Host
  context panel + link/unlink control on the monitor page. Frontend-only, no
  backend change (host metrics graphs are hand-rolled SVG — no charting dependency);
  monitor↔host data is read from the versioned `/api/v1/monitors` endpoint.
- **Agent packaging & distribution (spec 082)** — the host agent ships as real
  artifacts instead of a build-from-source step. A multi-arch
  (`linux/amd64,arm64`) container image `ghcr.io/denisakp/ogoune-agent` (distroless
  static, nonroot) plus static release binaries (`ogoune-agent-linux-{amd64,arm64}`
  + `SHA256SUMS`) are built and published by `release.yml` on every tag, versioned
  in lockstep with the API image. Docker Compose gains an agent service: the dev
  stack auto-registers a `local` host and hands the agent its credential
  (zero-touch dogfood), while the prod stack keeps it opt-in behind
  `profiles: [agent]` with an operator-supplied credential — no secret is ever
  baked into an image, layer, or committed compose file. The agent's default
  config path moves to `/etc/ogoune/agent.cfg` (env-style, doubling as the systemd
  `EnvironmentFile` / `docker --env-file`), and it now logs a warning when
  connecting over plaintext `ws://` to a remote host (use `wss://` in production).
- **Agent-down alerting (spec 083)** — the server now notifies you when an
  agent-backed host stops reporting. A recurring liveness scan raises a single
  in-app feed notification ("Host X went offline") once a host has been
  continuously offline past `HOST_FRESHNESS_THRESHOLD`, and a matching "back
  online" notification on recovery — one alert per offline episode (flap- and
  restart-safe, tracked in a new `host_alert_state` table). Optional email
  delivery via the oldest SMTP channel (`AGENT_DOWN_EXTERNAL_DELIVERY=true`).
  Configurable via `AGENT_DOWN_ALERTS_ENABLED` / `AGENT_DOWN_SCAN_INTERVAL`;
  fail-safe (alert/delivery failures never disturb monitoring).
- **Unread-notification escalation (spec 083)** — the server now escalates
  actionable feed notifications (incidents and agent-down alerts) that stay
  **unread** too long. A recurring scan emails a single grouped digest ("N unread
  notifications need attention" plus a short list) via the oldest SMTP channel,
  batched (one digest, not one email per notification) and deduplicated — re-sent
  only when a newer qualifying notification appears, never once the operator has
  read them; purely informational entries are ignored. Configurable via
  `NOTIFICATION_ESCALATION_ENABLED` (default `true`),
  `NOTIFICATION_ESCALATION_SCAN_INTERVAL` (`15m`), and
  `NOTIFICATION_ESCALATION_UNREAD_AGE` (`30m`). Fail-safe: with no SMTP channel it
  silently no-ops, and a send failure never disturbs monitoring.

### Changed

- All repositories are backed by sqlc-generated query bindings. Every
  `internal/repository/store/*_sqlc.go` wrapper is the sole implementation of
  its `port.*Repository` interface.
- Postgres is driven directly by `pgx/v5` + `pgxpool`; SQLite by
  `modernc.org/sqlite` via `database/sql`.
- Migrations are applied by a thin `database/sql` runner over the SQL files
  under `internal/database/migrations/{postgres,sqlite}/`. Startup fails fast on
  any apply error, wrapping the failing file + dialect in the returned error.

### Removed

- No GORM dependency: the tree ships without `gorm.io/*` or
  `github.com/glebarez/sqlite`, and without GORM struct tags or lifecycle
  hooks. ID generation, encryption, and decryption live explicitly in the sqlc
  Create/Update wrappers; `EnsureID()` is the remaining plain method on `Base`.

### Deprecated

- **Legacy `SQLC_*` environment flags** (16 vars) are no longer read by the
  binary. They are silently ignored — leaving them in your `.env` is safe and
  has no effect. The regression test `TestLegacyFlagsSilentlyIgnored` guards
  this behaviour going forward.
- **Agent YAML config at `/etc/ogoune-agent.yaml`** — replaced by the env-style
  `/etc/ogoune/agent.cfg` (spec 082). Existing installs keep working via
  environment variables and flags; point `--config` / `OGOUNE_CONFIG` at the old
  file if you must. Docs and the shipped example now use the new path/format.

### Performance

- `GET /api/v1/monitors` and `GET /api/v1/incidents` p95 latency, and cold-boot
  p95, are all within ±10 % of the pre-migration baseline captured before the
  GORM-removal commit.

### Documentation

- **ADR reference**: [`docs/adrs/0003-sqlc-replaces-gorm.md`](docs/adrs/0003-sqlc-replaces-gorm.md)
  — the strategic decision record covering context, alternatives, and the
  migration plan.
- **Contributor guide**: `internal/repository/sqlc/README.md` — 9-step
  walkthrough for adding a new repository, sqlc-only.
- **Patterns catalogue**: `internal/repository/sqlc/PATTERNS.md`.
- **Public documentation site** — VitePress site under `nebula/`, published at
  [docs.ogoune.com](https://docs.ogoune.com), with a live OpenAPI reference
  rendered from `api/openapi/v1.json`. Auto-deployed on Vercel.

### Fixed

- **Docker image build** — the go-builder stage now copies `api/` so the
  embedded OpenAPI spec (`//go:embed v1.json`) resolves. The release image
  previously failed to compile (`no required module provides package
  .../api/openapi`).
- **CI (license guards)** — pin pnpm via `web/package.json`, add the missing
  `web/.nvmrc` (node 24), and bump `pnpm/action-setup` + `actions/upload-artifact`
  for the updated GitHub runner.
