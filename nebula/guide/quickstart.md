# Quickstart

One container, no external dependency. You need Docker.

## Run it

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

Your data lives in the `ogoune_data` volume. `SQLITE_PATH` must point inside `/data`: without it the database is written inside the container and lost with it.

::: warning
Keep `ogoune.env`: it holds the key that encrypts your stored credentials. If you lose it, they cannot be recovered.
:::

Prefer Docker Compose, or PostgreSQL and Redis? See [Self-hosting](/self-host/). To run from source, see [Single instance](/self-host/single-instance#from-source).

## Log in

Open `http://localhost:9596` and log in with the email and password you set.

There is no default password. If you did not set `AUTH_PASSWORD`, the server generates one on first start and prints it in its log:

```bash
docker logs ogoune 2>&1 | grep AUTH_PASSWORD
```

These two variables create the first account only. Changing them later does not change an existing password.

## Add a monitor

Create a new monitor from the **Monitors** page:

| Field | Example | Notes |
|---|---|---|
| Name | `My website` | Shown on the dashboard |
| Type | HTTP | See [Monitor types](/guide/monitor-types) for the others |
| Target | `https://example.com` | Full URL for HTTP, `host:port` for TCP |
| Interval | 300 | Seconds between checks. The first check runs after one interval |
| Timeout | 10 | Seconds before a check counts as failed |
| Confirmation checks | 2 | Consecutive failures before an incident opens. `1` alerts at once |
| Confirmation interval | 30 | Seconds between those checks |

With these values, a site that goes down is checked again 30 seconds later, and you are alerted only if it is still down.

## Get alerted

Under **Settings → Notifications**, add a channel, then press **Send test**. Mark it as default so that it receives the alerts of every monitor that has no channel of its own. See [Notifications](/guide/notifications).

Something not working? See [Troubleshooting](/self-host/troubleshooting). Next: [Core concepts](/guide/concepts).
