# Notifications

Ogoune dispatches alerts when incidents open and resolve.

## Channels

- **SMTP** (email)
- **Slack** (incoming webhook)
- **Webhook** (generic: Ogoune POSTs its own JSON to any HTTP endpoint)

Discord, Google Chat and Microsoft Teams have no dedicated channel yet. They expect their own
message format, so they need a service in between that accepts Ogoune's JSON.

Each channel has a **Send test** button that delivers a clearly labelled test message through the
same path real alerts use.

## Credential security

Channel credentials are encrypted at rest with **AES-256-GCM**. They are never stored in plaintext.

## Monthly reports

Ogoune can also email a monthly uptime recap — see [Scheduled reports](/guide/reports).
