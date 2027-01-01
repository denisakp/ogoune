# Escalation

::: danger Escalation policies do not send anything yet
The **Escalation** page lets you create, order and enable policies, and they are saved. But **no part of Ogoune runs them today**: when an incident opens, no step is executed. Do not rely on a policy to reach someone.
:::

## What works today

- **Notification channels.** When an incident opens, the channels that apply to the monitor are all notified at once. See [Which channel is used](/guide/notifications#which-channel-is-used).
- **Reminders** while an incident stays open, to the same channels. They are off by default: set `REMINDER_INTERVAL_MINUTES`. See [Configuration](/self-host/configuration).
- **An email digest of unread alerts**, sent when alerts stay unread in the interface. See [Missed-alert escalation](/self-host/agent#missed-alert-escalation).
- **PagerDuty.** For steps, delays and on-call rotations, link a PagerDuty channel and define the escalation there.

## What a policy contains

A policy applies to a component or a tag. It has ordered steps, each with a delay of 1 to 1440 minutes and its channels. When several active policies match a monitor, the first in the list is meant to apply. You can prepare policies now; this page will say when they run.
