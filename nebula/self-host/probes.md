# Check from several locations (probes)

A monitor normally runs from the place Ogoune runs. If that place has a network problem, every monitor looks down; if a region is down, you may not see it. **Locations** let you run the same monitor from several places and open an incident only when enough of them agree.

Nothing changes for monitors you do not touch: a monitor with no extra location is checked exactly as before.

## How it works

- The **main instance** is always a location (called "Main instance").
- A **probe** is the `ogoune-agent` binary started with the `probe` subcommand, on a machine you run elsewhere. It only makes outbound HTTPS calls to your instance: it asks for work, runs the check, posts the result. You open no inbound port.
- Per monitor you choose its locations and **how many must fail** ("N of M"). The default is a majority.
- Your existing settings keep their meaning: the number of confirmation checks, flap detection, reminders and notifications apply to the monitor as a whole. You get one incident and one alert per monitor, never one per location.

## Register a location

1. Open **Settings → Locations** and add a location. The credential (`lc_live_…`) is shown **once**; copy it.
2. On the probe machine:

```bash
OGOUNE_URL=https://ogoune.example.com \
OGOUNE_LOCATION_TOKEN=lc_live_xxxxxxxx \
ogoune-agent probe
```

Probes refuse private and loopback targets by default, like the instance. To check targets on the probe's own network set `OGOUNE_ALLOW_PRIVATE_TARGETS=true` on the probe.

Use `https://`. The probe warns if you point it at plain `http://` on another host.

The location shows as **never connected** until its first contact. A monitor can only be assigned to a location that has connected, because the probe declares which check types it can run.

## Choose locations for a monitor

In the monitor's **Locations** section pick the locations and the number that must fail. Rules:

- At least one location; at most 10.
- "N" is between 1 and the number of selected locations.
- The location must support the monitor type (HTTP, TCP, DNS, ICMP, keyword). Heartbeat monitors run no check, so they cannot use probes. Protocol checks run from the main instance only.
- If the monitor has stored credentials, each probe only receives them if you turn on **allow credentials** for that monitor and location. By default a probe receives only what it needs to reach the target.

## What a silent location means

A probe that is offline, slow or has lost a capability is **not** counted as a failure, and it never hides one:

- If enough other locations still say "down", the round fails.
- If the answer cannot be decided (for example 1 down, 1 not reporting, 2 required), the round is **undecided**: no failure and no success is recorded, and the confirmation check is retried.
- The monitor shows **Checks impaired** when a location is not reporting, and **Not being checked** when none is.
- A probe that stops reporting raises a notification in the in-app feed, once, with a recovery notice when it returns. Set `AGENT_DOWN_EXTERNAL_DELIVERY=true` (the same setting as host offline alerts) to also send these notices by email through your oldest SMTP channel. A location outage alone never opens an incident.

## Rotate, disable, delete

- **Rotate** gives a new credential; the old one stops working immediately.
- **Disable** removes the location from every monitor's count and its probe is refused on the next request.
- **Delete** removes it from every monitor. A monitor left with no location falls back to the main instance; a required number above the remaining count is lowered. You see the list of adjusted monitors.

## Incidents and clocks

The incident timeline records which locations were failing, passing or not reporting when it opened and closed. Results are timed by the instance when it receives them, never by the probe's clock. A result that arrives after a round closed is kept for display but never changes the decision.

## Limits

Probes run the standard check strategies, so the same private-address protections apply. Protocol checks (databases, brokers) run from the main instance only, and the release agent is built without them (`-tags probe`), which keeps it small.
