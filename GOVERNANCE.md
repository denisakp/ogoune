# How Ogoune is run

> Ogoune is a fully open-source project. There is no paid edition and no hosted offer.

Earlier versions of this page described an open-core model: a Community Edition, a commercial Enterprise Edition and a managed Cloud. That plan is dropped ([ADR 0014](./docs/adrs/0014-fully-open-source.md)). No Enterprise feature was ever shipped, so nothing is lost: what you run today is all of Ogoune.

---

## What you can count on

### 1. Apache 2.0, for all of it

Every file in the repository is under the **Apache License 2.0** (see [`LICENSE`](./LICENSE)):

- Commercial use allowed, no royalties
- Modification, fork and redistribution permitted
- No copyleft obligation

Code released under Apache 2.0 stays available under those terms, forever.

### 2. No feature held back

No licence key, no locked feature, no "upgrade" button. A feature that is on the [roadmap](./docs/roadmap.md) and gets built ships to everyone.

### 3. Zero telemetry

Ogoune sends **no data** to us. No phone-home, no third-party analytics, no tracking. Your data stays on your infrastructure. See [ADR 0007](./docs/adrs/0007-zero-telemetry-ce.md).

### 4. It outlives its maintainer

The code is on GitHub under a permissive licence. If maintenance stops, any fork can carry on, with all the rights Apache 2.0 grants.

---

## How it is maintained

Ogoune is developed and maintained by one person, on a best-effort basis. There is no SLA and no paid support. Bugs and questions go to [GitHub Issues](https://github.com/denisakp/ogoune/issues) and [Discussions](https://github.com/denisakp/ogoune/discussions); security reports follow [SECURITY.md](./SECURITY.md).

The most useful ways to help: report bugs, improve the docs, send pull requests ([CONTRIBUTING.md](./CONTRIBUTING.md)).

---

## Giving credit

If you redistribute Ogoune or a work based on it, Apache 2.0 requires you to pass on the licence and the copyright and attribution notices, including the content of the [`NOTICE`](./NOTICE) file.

Beyond that, a visible mention of Ogoune with a link to the [repository](https://github.com/denisakp/ogoune) is appreciated. It is a request, not a licence condition.

---

## Historical licensing note

Ogoune's core was previously licensed under **AGPL v3**. The relicensing to Apache 2.0 predates any tagged release — no version was ever published under AGPL. Any copy obtained under AGPL remains governed by AGPL in perpetuity.

Releases from `v1.0.0-beta` to `v1.0.0-beta.12` carried a separate source-available licence (`LicenseRef-Ogoune-EE`) on one small package, `internal/ee/`, which only detected the edition. The package and its licence were removed afterwards.
