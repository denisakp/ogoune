# Status pages

A **public status page** exposes your uptime to the outside world — customers,
teammates, or a public audience — without giving anyone access to Ogoune itself.
It aggregates your monitors and components into a single at-a-glance verdict, a
per-monitor 90-day uptime bar, and a running incident history.

The data behind it is served by a set of **unauthenticated** JSON endpoints under
`/api/status`, so the page needs no API key and stays readable even while your
admin UI is locked down.

## What it shows

- An **overall verdict** — `operational`, `partial_degradation`, or `major_outage` — derived from your monitors' current states.
- **Components** grouping related monitors, each with its own aggregated state (`up`, `degraded`, `down`, `maintenance`, or `unknown`).
- A **90-day uptime ribbon** per monitor (`uptime_90d_ratio` plus a day-by-day `uptime_ribbon`).
- **Incidents** for the current month inline, with a full archive grouped by month.

## The public API

Fetch the live snapshot with a plain unauthenticated GET:

```bash
curl https://your-ogoune/api/status
```

```json
{
  "generated_at": "2026-08-03T09:00:00Z",
  "verdict": { "status": "operational", "label": "All systems operational", "color": "#22c55e" },
  "uptime_window": { "earliest_day": "2026-05-05", "latest_day": "2026-08-03" },
  "components": [
    {
      "id": "01J…",
      "name": "API",
      "aggregated_state": "up",
      "resources": [
        { "id": "01J…", "name": "Public API", "host": "api.example.com", "current_state": "up", "uptime_90d_ratio": 0.9993 }
      ]
    }
  ],
  "standalone_resources": [],
  "current_month_incidents": []
}
```

Companion endpoints: `/api/status/incidents` (archive, `from`/`to`/`component_id`
filters), `/api/status/incidents/{id}` (incident timeline),
`/api/status/uptime` (daily aggregates, `from` + `to` required), and
`/api/status/resource/{id}/windows` (24h / 7d / 30d / 90d rollups).

::: tip
Responses are short-cached (fresh for 60s, served stale up to 30s more), so a
status page under load never hammers your database.
:::

::: warning
Every monitor and component surfaced here is world-readable. Use component names
and monitor labels that you're comfortable exposing publicly — the page is meant
for customers, not internal detail.
:::

## Branding & settings

All status page settings live in the Ogoune admin UI under **Settings > Status page**.
They are also available over the API (`/api/settings/statuspage`, authenticated). The
fields below are the ones the server actually validates and stores.

### General

| Setting | Notes |
| --- | --- |
| Page name | Defaults to `Status Page` when left empty. |
| Homepage URL | Where your brand logo links to. |

### Logo and favicon

Three image slots can be uploaded: `light` (logo for light mode), `dark` (logo for dark
mode) and `favicon`.

- Accepted types: PNG, JPEG, SVG and WebP.
- Maximum size: **500 KB** per file. Larger files are rejected.
- Uploading a new file into a slot replaces the previous URL; deleting a slot clears it
  and removes the file from disk on a best-effort basis.
- Files are written under `<STATIC_DIR>/uploads/statuspage/`, which is
  `/app/static/uploads/statuspage/` in the container image.

::: danger Uploaded images are not displayed yet
In v1.0.0-beta.13 the upload succeeds and the file is stored, but its address
(`/static/uploads/statuspage/…`) answers with the web page instead of the image, so the
logo does not appear. The file is also outside the `/data` volume: it is lost when the
container is recreated. Name, colours and theme are not affected.
:::

The upload endpoint is `POST /api/settings/statuspage/logo?slot=light|dark|favicon`
(multipart form, field name `file`); `DELETE` on the same path clears the slot.

### Primary color

`primary_color` is a six-digit hex color such as `#4f46e5` (`#RRGGBB`; three-digit
shorthand and named colors are rejected). It defaults to `#4f46e5` when empty.

### Theme overrides

`theme_overrides` is a map of CSS variable names to values. Only the keys below are
accepted; any other key is rejected with an "invalid theme override key" error.

| Key | Controls | Accepted value |
| --- | --- | --- |
| `--status-bg` | Page background | `#RRGGBB` |
| `--status-text` | Text color | `#RRGGBB` |
| `--status-up` | "Operational" color | `#RRGGBB` |
| `--status-degraded` | "Degraded" color | `#RRGGBB` |
| `--status-down` | "Down" color | `#RRGGBB` |
| `--status-radius` | Corner radius | An integer from `0` to `99`, optionally followed by `px`, `rem` or `em` (for example `0`, `8`, `12px`, `1rem`) |

```json
{
  "primary_color": "#0ea5e9",
  "theme_overrides": {
    "--status-bg": "#0b1020",
    "--status-up": "#16a34a",
    "--status-radius": "12px"
  }
}
```

### Display options

Four checkboxes under **Display options**, all enabled by default:

- **Enable per-resource details page** (`enable_details_page`)
- **Show uptime percentage** (`show_uptime_percentage`)
- **Hide paused monitors** (`hide_paused_monitors`)
- **Show incident history** (`show_incident_history`)

### Analytics (Umami)

Set the **Umami website ID** (the UUID from Umami > Settings > Websites) and, if you
self-host Umami, the **Umami script URL**. The script URL defaults to
`https://cloud.umami.is/script.js` when left empty. Both values are exposed to the public
status page as part of its branding payload. Leave them empty to disable analytics.

### Custom domain

Enter a hostname such as `status.yourdomain.com` (lower-case, a valid fully-qualified
name; anything else is rejected). Saving a new or changed hostname resets verification to
`pending` and generates two DNS records for you to create:

| Type | Host | Value |
| --- | --- | --- |
| `CNAME` | your hostname | `status.ogoune.app` |
| `TXT` | `_ogoune-challenge.<your hostname>` | a random token shown in the UI |

Then use **Verify domain** (`POST /api/settings/statuspage/verify-domain`). Ogoune
resolves both records and reports each as `verified` or `failed` (with the error), and
sets the overall domain status:

| `custom_domain_status` | Meaning |
| --- | --- |
| `pending` | Hostname saved, not yet verified. |
| `verified` | Both records resolved correctly. |
| `failed` | At least one record is missing or mismatched. Fix DNS and verify again. |

Once the status is `verified`, requests reaching Ogoune with that `Host` header are served
the public status page. On that host only the status page, `/api/status/*`,
`/api/config/runtime` and `/api/health` are reachable; every other `/api/` path returns
404, so the admin API is not exposed on the public hostname.

`custom_domain_ssl_status` is `none`, `provisioning` or `active`. It depends on the
`SSL_PROVIDER` environment variable (`external` by default, or `letsencrypt` / `disabled`):

- `external` or `disabled`: Ogoune does not manage a certificate; the status stays `none`.
  Terminate TLS in front of Ogoune (reverse proxy, load balancer, CDN).
- `letsencrypt`: after a successful verification the status moves to `provisioning`.
  Automatic issuance is not completed by Ogoune today, so the status does not reach
  `active` on its own. Plan to terminate TLS yourself.

::: warning
The CNAME target is fixed to `status.ogoune.app`. If you self-host, point your hostname at
your own Ogoune instance with a CNAME/A record at your DNS provider as appropriate; the
verification step compares against the record values shown in the UI.
:::

### "Powered by Ogoune" attribution

The public status page shows a "Powered by Ogoune" footer that links to the project.
It is always displayed and there is no setting to turn it off.

Next: [Incidents](/guide/incidents).
