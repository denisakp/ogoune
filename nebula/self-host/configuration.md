# Configuration

Ogoune is configured with environment variables. It also reads a `.env` file in its working directory. A commented sample is in [`.env.example`](https://github.com/denisakp/ogoune/blob/main/.env.example).

Only `APP_SECRET_KEY` is required. Durations are written like `30s`, `15m` or `168h`.

## Keys and first account

| Variable | Default | Description |
|---|---|---|
| `APP_SECRET_KEY` | *(required)* | 64 hexadecimal characters: `openssl rand -hex 32`. Encrypts stored credentials; if you lose it they cannot be recovered. To keep it in HashiCorp Vault instead, see [Encryption keys & Vault](/self-host/encryption-keys), which also lists the `VAULT_*` variables. |
| `JWT_SECRET` | generated | Signs sessions. When empty, one is generated and saved as `.jwt_secret` next to the SQLite file. The repository's `docker-compose.yml` requires it. |
| `AUTH_EMAIL` | `zoltar@ogoune.test` | Email of the first account, created on first start. |
| `AUTH_PASSWORD` | generated | Its password. When empty, one is generated and printed in the log. |

## Application

| Variable | Default | Description |
|---|---|---|
| `APP_PORT` | `9596` | Port the server listens on. |
| `APP_ENV` | `development` | Set to `production` to always send the HSTS header. Otherwise it is sent only on TLS requests. |
| `APP_BASE_URL` | `http://localhost:5173` | Public address of your instance. Used in links: PagerDuty alerts and two-factor resets. |
| `STATIC_DIR` | `web/dist` | Where the web interface is served from. Already set in the container image. |
| `UPLOADS_DIR` | `uploads` | Where uploaded status page logos are stored. Already set to `/data/uploads` in the container image. |
| `LOG_FORMAT` | `json` | `json` or `text`. |
| `LOG_LEVEL` | `info` | `debug`, `info`, `warn` or `error`. |
| `ENABLE_SWAGGER` | `false` | Serves the interactive API documentation at `/api/v1/docs/`. |

## Database

| Variable | Default | Description |
|---|---|---|
| `DB_DRIVER` | `sqlite` | `sqlite` or `postgres`. |
| `SQLITE_PATH` | `ogoune.db` | Path of the database file. In a container, put it in a volume: `/data/ogoune.db`. |
| `DATABASE_URL` | *(empty)* | PostgreSQL address, required with `postgres`. |
| `DB_LOG_LEVEL` | `error` | `silent`, `error`, `warn` or `info`. |

## Scheduler

| Variable | Default | Description |
|---|---|---|
| `SCHEDULER_MODE` | `timingwheel` | `timingwheel` (in-process) or `asynq` (Redis). |
| `REDIS_URL` | `localhost:6379` | Plain `host:port`, without `redis://`. Used with `asynq` only. |
| `SCHEDULER_MAX_WORKERS` | `10` | Checks that can run at the same time. |
| `SCHEDULER_TICK_INTERVAL` | `1s` | How often the in-process scheduler looks for due checks. |
| `SCHEDULER_SHUTDOWN_TIMEOUT` | `15s` | Time given to running checks when the server stops. |
| `SCHEDULER_NOTIFICATION_QUEUE_SIZE` | `100` | Size of the in-process notification queue. |

## Checks and alerting

Monitors can override the confirmation and expiry values.

| Variable | Default | Description |
|---|---|---|
| `CONFIRMATION_CHECKS` | `2` | Consecutive failures before an incident opens. |
| `CONFIRMATION_INTERVAL` | `30` | Seconds between those checks. |
| `EXPIRY_ALERT_THRESHOLDS` | `30,14,7,1` | Days before a certificate or domain expires. |
| `FLAP_DETECTION_ENABLED` | `true` | Quiets monitors that keep switching between up and down. |
| `FLAP_THRESHOLD` | `4` | Status changes that count as flapping… |
| `FLAP_WINDOW_SECONDS` | `600` | …within this many seconds. |
| `FLAP_MAX_DURATION_MINUTES` | `30` | Longest time a monitor is kept in the flapping state. |
| `REMINDER_INTERVAL_MINUTES` | `0` | Reminders for an incident that stays open. `0` turns them off. |
| `GROUPING_WINDOW_SECONDS` | `30` | Failures of one component within this window make one notification. |
| `NOTIFICATION_ESCALATION_ENABLED` | `true` | Emails a digest of unread in-app notifications to the oldest SMTP channel. |
| `NOTIFICATION_ESCALATION_SCAN_INTERVAL` | `15m` | How often unread notifications are looked at. |
| `NOTIFICATION_ESCALATION_UNREAD_AGE` | `30m` | How long a notification stays unread before it is emailed. |
| `NOTIFICATION_RETENTION_DAYS` | `90` | How long in-app notifications are kept. |
| `ENABLE_ICMP` | `false` | Allows [ICMP monitors](/guide/monitor-types#icmp). |

## Security

| Variable | Default | Description |
|---|---|---|
| `ALLOW_PRIVATE_TARGETS` | `false` | Allows monitors on private and loopback addresses. Keep it off if people you do not trust can add monitors. |
| `CORS_ALLOWED_ORIGINS` | *(empty)* | Comma-separated origins allowed to call the API from a browser. Empty means same origin only. |
| `RATE_LIMIT_AUTH` | `10/1m` | Limit on the login endpoints, as `count/duration`. |
| `RATE_LIMIT_GLOBAL` | `100/1m` | Limit on the authenticated endpoints. |
| `SSL_PROVIDER` | `external` | `external`, `letsencrypt` or `disabled`; any other value stops the server at startup. See [custom domains](/guide/status-pages). |

## Host agent

| Variable | Default | Description |
|---|---|---|
| `HOST_METRICS_RETENTION_DAYS` | `30` | How long host metrics are kept. |
| `HOST_METRICS_RAW_WINDOW` | `168h` | How long every sample is kept. Older ones are thinned to one a minute. |
| `HOST_EVENTS_RETENTION_DAYS` | `90` | How long kernel events are kept. |
| `HOST_FRESHNESS_THRESHOLD` | `45s` | A host is online while its last sample is more recent than this. |
| `AGENT_DOWN_ALERTS_ENABLED` | `true` | In-app notification when a host stops reporting, and when it is back. |
| `AGENT_DOWN_SCAN_INTERVAL` | `20s` | How often hosts are checked. |
| `AGENT_DOWN_EXTERNAL_DELIVERY` | `false` | Also emails those notifications, and those about [probes](/self-host/probes), through the oldest SMTP channel. |

The agent's own settings are on the [Host agent](/self-host/agent) page.

## Metrics

| Variable | Default | Description |
|---|---|---|
| `ENABLE_METRICS` | `false` | Serves [Prometheus metrics](/self-host/observability) at `/metrics`. |
| `METRICS_TOKEN` | *(empty)* | Token required to read them. |
