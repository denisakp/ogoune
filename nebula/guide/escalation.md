# Escalation

An escalation policy alerts more channels, step by step, while an incident stays open and nobody has taken charge of it. Create policies in **Settings → Escalation**.

A policy **adds** to the [usual alert](/guide/notifications#which-channel-is-used): that one is still sent when the incident opens, at the same moment and to the same channels.

## Create a policy

1. Choose what it applies to: a component or a tag.
2. Add one to five steps. Each has a delay of 1 to 1440 minutes and one or more channels.
3. Save it and leave it enabled.

The first delay counts from the opening of the incident. Each following one counts from the moment the previous step was sent.

| Step | Delay | Channels | Sent, for an incident opened at 02:00 |
|---|---|---|---|
| 1 | 5 min | Team Slack | 02:05 |
| 2 | 10 min | On-call email | 02:15 |
| 3 | 30 min | Manager email | 02:45 |

When several enabled policies match a monitor, **the first one in the list applies, alone**. Use the arrows to change the order.

Each policy shows how many active monitors it covers; a monitor taken by a policy above is not counted. A warning appears when a policy covers nothing, or when every channel of a step is disabled or deleted.

::: warning One message per incident
Each incident has its own escalation. If 20 monitors of a component go down together, each step sends 20 messages to each of its channels.
:::

## What ends it

- The incident is resolved.
- Someone **acknowledges** it. See [Acknowledge an incident](/guide/incidents#acknowledge-an-incident).
- The last step was sent.
- The monitor is paused or deleted.

Every channel alerted by a step receives **one** recovery message when the incident is resolved, even if it was also in the usual alert. This is also true after an acknowledgement.

## When a step waits

A step is not sent while the monitor is in a [maintenance window](/guide/maintenance-windows) or is flapping. It is sent afterwards, only if a new check still finds the monitor down. The incident page says what it is waiting for.

## Messages

A step carries the same facts as the usual alert, and says which step it is:

- **Email:** the subject starts with `[Escalation 2/3]`, and a line gives the policy, the step and how long the incident has been open.
- **Slack:** the first line is `Escalation 2/3 (Payments), down for 15 min`.
- **Webhook:** the body has an `escalation` object. See [Webhook](/guide/notifications#webhook).
- **PagerDuty:** the step updates the alert already open for the incident. It does not page a second time.

## Good to know

- **A restart loses nothing.** A step that fell due while the server was stopped is sent once at start-up, and the next delay counts from then. If the server is killed in the middle of a send, that message may arrive twice: the channel never confirmed it.
- **A failed send is not repeated.** The incident page shows it as failed, the other channels are still alerted, and the next step keeps its time.
- **Editing, disabling or deleting a policy** changes nothing for the incidents already open: they keep the version they started with.
- **Incidents already open when you upgrade** to the first version that runs policies do not escalate.
- **Delays are precise to a few seconds.** Due steps are looked for every 5 seconds.

## Other ways to be reminded

- **Reminders** go to the usual channels while an incident stays open, until someone acknowledges it. They are off by default: set `REMINDER_INTERVAL_MINUTES`. See [Configuration](/self-host/configuration).
- **An email digest of unread alerts** is sent when alerts stay unread in the interface. See [Missed-alert escalation](/self-host/agent#missed-alert-escalation).
- **PagerDuty** is the better tool for on-call rotations and phone calls, which Ogoune does not have.
