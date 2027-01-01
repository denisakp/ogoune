# Troubleshooting

Start with the log and the health endpoint:

```bash
docker logs ogoune
curl http://localhost:9596/health   # → OK
```

## The container stops at startup

The last log line says why. Most often `APP_SECRET_KEY` is missing or malformed: it must be 64 hexadecimal characters, the output of `openssl rand -hex 32`.

If port 9596 is already taken, publish another one: `-p 9090:9596`.

## My data is gone after I recreated the container

The database must be inside a volume. You need both the volume and the path: `-v ogoune_data:/data` **and** `SQLITE_PATH=/data/ogoune.db`. If you have been running without `SQLITE_PATH`, [move your database](/self-host/upgrading#v1-0-0-beta-13) before you recreate the container.

## `permission denied` on the database

The container runs as the user `ogoune`, which must own the files in `/data`. This happens after copying a database in by hand. The [same procedure](/self-host/upgrading#v1-0-0-beta-13) shows the `chown`.

## No check ever runs with Redis

Look for `too many colons in address` in the log. `REDIS_URL` must be `host:port`, without `redis://`.

## My monitor stays pending

The first check runs after one full interval. With an interval of 300, wait five minutes.

## I cannot monitor a machine on my own network

Private addresses are refused by default, so that someone with an account cannot use Ogoune to reach your internal network. If you trust everyone who can add monitors, set `ALLOW_PRIVATE_TARGETS=true`.

## I receive no alert

1. Press **Send test** on the channel, under **Settings → Notifications**. If it fails, the channel settings are wrong.
2. Check that the channel is the default one, or is assigned to the monitor. See [which channel is used](/guide/notifications#which-channel-is-used).
3. Open the incident. Its timeline has a `resource_down_alert` step when an alert was sent.

Gmail answers "authentication failed"? Use an [App password](/guide/notifications#email-smtp), not your account password.

## My heartbeat monitor says the job did not run

Check the address your job calls. It must be `/api/ping/…`, as shown on the monitor's page. Without `/api`, the server answers `200` with the web page and records nothing.

## ICMP is unavailable

ICMP is off by default. Set `ENABLE_ICMP=true` and restart. `GET /api/system/capabilities` then says whether the runtime allows it; some hosts also need `--cap-add NET_RAW`. Ogoune starts either way, and the other monitor types are not affected.

Still stuck? [Open an issue](https://github.com/denisakp/ogoune/issues) or ask in [Discussions](https://github.com/denisakp/ogoune/discussions).
