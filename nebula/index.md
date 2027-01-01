---
layout: home

hero:
  name: Ogoune
  text: Uptime monitoring that confirms before it cries wolf.
  tagline: Verifies failures before alerting. No more 3am pages for a 2-second network blip.
  image:
    src: /dashboard.png
    alt: Ogoune dashboard
  actions:
    - theme: brand
      text: Get started
      link: /guide/
    - theme: alt
      text: Self-host
      link: /self-host/
    - theme: alt
      text: View on GitHub
      link: https://github.com/denisakp/ogoune

features:
  - title: Confirmed failures only
    details: Requires N consecutive failed checks before opening an incident. Flap detection and alert grouping built in.
  - title: Fully open source
    details: Apache 2.0, no paid edition, no locked feature. Runs as one container on SQLite, or with PostgreSQL and Redis for a larger fleet.
  - title: Many monitor types
    details: HTTP, TCP, DNS, ICMP, keyword, and protocol checks — with SMTP, Slack, Discord, Google Chat, Teams, and webhook alerts.
  - title: Your data stays yours
    details: Self-hosted, with no telemetry and no phone-home.
---
