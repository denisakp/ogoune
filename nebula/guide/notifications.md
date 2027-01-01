# Notifications

Ogoune dispatches alerts when incidents open and resolve.

## Channels

- **SMTP** (email)
- **Slack** (incoming webhook)
- **Webhook** (generic: Ogoune POSTs its own JSON to any HTTP endpoint)
- **PagerDuty** (opens and closes alerts through the Events API v2, see below)

Discord, Google Chat and Microsoft Teams have no dedicated channel yet. They expect their own
message format, so they need a service in between that accepts Ogoune's JSON.

Add them under **Settings → Notifications**. Each channel has a **Send test** button that delivers a
clearly labelled test message through the same path real alerts use.

## Which channel is used

For each monitor, Ogoune uses:

1. the channels assigned to the monitor, if there is at least one;
2. otherwise, the default channels.

So a monitor with its own channel no longer alerts the default one. If nothing matches, the incident is
recorded but nobody is told: keep at least one default channel.

To alert other people when an incident lasts, add an [escalation policy](/guide/escalation).

## Email (SMTP)

You need the host, port, username and password of a mail server, a sender and a recipient.

| Provider | Host | Port |
|---|---|---|
| Gmail | `smtp.gmail.com` | 587 |
| Mailgun | `smtp.mailgun.org` | 587 |
| Postmark | `smtp.postmarkapp.com` | 587 |
| SendGrid | `smtp.sendgrid.net` | 587 |

**Gmail** refuses your account password here. Turn on 2-Step Verification in your
[Google account](https://myaccount.google.com/security), create an **App password**, and use that.

## Slack

1. In [api.slack.com/apps](https://api.slack.com/apps), create an app **From scratch** in your workspace.
2. Under **Incoming Webhooks**, turn the feature on, then **Add New Webhook to Workspace** and pick a
   channel.
3. Copy the address, which starts with `https://hooks.slack.com/`, into a Slack channel in Ogoune.

## Webhook

Ogoune sends a `POST` with a JSON body to your address. Any `2xx` answer counts as delivered. For an
incident:

```json
{
  "type": "incident",
  "status": "DOWN",
  "message": "HTTP Request Failed"
}
```

`status` is `UP` when the incident is resolved. An `explanation` object is added when the monitored host
reported a related kernel event, and keyword monitors add `keyword`, `keyword_mode` and `failure_cause`.
When the message comes from an [escalation](/guide/escalation) step, the body also has:

```json
"escalation": { "policy": "Payments", "step": 2, "total_steps": 3, "open_minutes": 15 }
```

Other notifications (flapping, reminders, expiry, components) have their own fields.

If you set a secret, each request carries `X-Ogoune-Signature: sha256=<hex>`, the HMAC-SHA256 of the raw
body with that secret.

## PagerDuty

A PagerDuty channel pages your on-call team when a monitor is confirmed down and closes the alert
when it recovers.

1. In PagerDuty, open the service you want paged, then **Integrations** and add an
   **Events API v2** integration. Copy its **Integration Key**.
2. In Ogoune, go to **Settings, Notifications**, add a channel, pick **PagerDuty** and paste the key.
3. Choose the **region** of your PagerDuty account (US or EU) and the **severity** alerts are opened
   with (critical by default).
4. Press **Send test**. A "Ogoune test - safe to ignore" alert is opened at `info` severity and closed
   immediately. If PagerDuty refuses the key, the reason is shown. A successful test means PagerDuty
   accepted the event: PagerDuty also accepts a well-formed key that does not exist, so check that the
   test alert actually appears in your service.

How it behaves:

- **One alert per incident.** The alert is tied to the Ogoune incident, so recovery resolves that
  same alert and a repeated failure never opens a second one. A new outage is a new alert.
- **What the alert says:** the monitor name and cause, its type and target, when the outage started,
  and a link back to the incident (the link needs `APP_BASE_URL` set to your public address). The
  outage duration is the time between the alert opening and resolving on PagerDuty's timeline.
- **Escalation steps** re-send the open event with the same key and the step in the alert details, so they
  update the alert instead of paging again.
- **Reminders** for a still-open incident re-send the open event with the same key, which PagerDuty
  treats as already known.
- **Only incidents page.** Flapping, certificate or domain expiry, component and report
  notifications are never sent to PagerDuty.
- **If PagerDuty is unreachable,** Ogoune retries briefly (about 20 seconds at most), then records the
  failure on the channel like any other channel. Other channels still receive the alert.
- The integration key is encrypted at rest and never shown again after saving; leave the field blank
  when editing to keep it.

Acknowledging an alert in PagerDuty does not acknowledge the incident in Ogoune.

## Credential security

Channel credentials are encrypted at rest with **AES-256-GCM**. They are never stored in plaintext.

## Monthly reports

Ogoune can also email a monthly uptime recap — see [Scheduled reports](/guide/reports).
