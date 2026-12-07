# Notifications

Ogoune dispatches alerts when incidents open and resolve.

## Channels

- **SMTP** (email)
- **Slack** (incoming webhook)
- **Webhook** (generic: Ogoune POSTs its own JSON to any HTTP endpoint)
- **PagerDuty** (opens and closes alerts through the Events API v2, see below)

Discord, Google Chat and Microsoft Teams have no dedicated channel yet. They expect their own
message format, so they need a service in between that accepts Ogoune's JSON.

Each channel has a **Send test** button that delivers a clearly labelled test message through the
same path real alerts use.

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
