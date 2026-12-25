<div align="center">

<img src="docs/assets/hero.svg" width="100%" alt="Fleet: every site, still running. Offline-first edge fleet control plane.">

[![CI](https://github.com/zyvorai/zyvorai-fleet/actions/workflows/ci.yml/badge.svg)](https://github.com/zyvorai/zyvorai-fleet/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/zyvorai/zyvorai-fleet?label=release&color=0071e3)](https://github.com/zyvorai/zyvorai-fleet/releases)
[![License: Zyvor Production Licence v2.0](https://img.shields.io/badge/license-Zyvor_Production_Licence_v2.0-0071e3)](LICENSE)

[Quickstart](#quickstart) &nbsp;·&nbsp; [Docs site](https://zyvorai.github.io/zyvorai-fleet/docs/) &nbsp;·&nbsp; [Tutorial](docs/TUTORIAL.md) &nbsp;·&nbsp; [FAQ](docs/FAQ.md)

</div>

![The control plane declares; each site keeps going](docs/ux/readme-how-it-works.jpg)

Offline-first edge fleet control plane for Linux, Kubernetes, containers and virtual machines. The control plane declares what should run. A small `fleet-agent` pulls that desired state, caches the complete revision locally, and keeps reconciling it when the WAN disappears, with no arbitrary remote shell.

## Quickstart

Requirements: Go 1.27+ (and Node, which `make check` uses to syntax-check the console).

```bash
git clone https://github.com/zyvorai/zyvorai-fleet.git
cd zyvorai-fleet
make check && make build
```

Start the control plane:

```bash
export ZYVOR_FLEET_ADMIN_PASSWORD='zyvor-fleet-demo'
export ZYVOR_FLEET_SESSION_SECRET='local-demo-session-secret-change-me-1234567890'

./bin/fleetd --demo
```

Open **http://127.0.0.1:8080** and sign in as `admin@zyvor.local` / `zyvor-fleet-demo`. `--demo` is not for production. In a second shell, enroll a site:

```bash
export ZYVOR_FLEET_ENROLLMENT_TOKEN='zf_enroll_demo-local-only'

./bin/fleet-agent \
  --server http://127.0.0.1:8080 \
  --name factory-pune-01 \
  --region india-west \
  --labels class=factory,tier=production
```

Compose demo (control plane and two simulated sites): `docker compose up --build`. Guided walkthrough: [docs/TUTORIAL.md](docs/TUTORIAL.md). CLI: [`fleetctl` walkthrough](docs/TUTORIAL.md#9-the-same-workflow-from-fleetctl).

## What you get

| Feature | What it does |
|---|---|
| **Offline autonomy** | The agent caches the whole desired revision (`0600`), keeps reconciling through WAN loss and replays queued events. |
| **Pull-based agents** | No inbound management port on the site and no generic server-triggered shell. |
| **Typed adapters** | `systemd`, `container` (Docker/Podman), `k3s` and opt-in `qemu`. [Adapters](docs/RUNTIME_ADAPTERS.md) |
| **Wave rollouts** | Approval, windows, canary waves, failure budgets, pause, abort, retry and rollback; site cordons. |
| **Access and audit** | RBAC, scoped API tokens, HMAC-signed webhooks and a bounded mutation audit trail. |
| **Console and metrics** | Embedded console with no CDN, `fleetctl`, Prometheus `/metrics`; OTA assignment and events endpoints. |

## Maturity

Fleet is a single-writer control plane. A transactional HA storage adapter, signed artifacts, agent OTA and air-gap OCI bundles are **not present yet** ([product plan](docs/PRODUCT_PLAN.md)). OTA assignment and events endpoints exist, and the agent can merge hardware metadata from [Device Agent](https://github.com/zyvorai/zyvor-device-agent) with `-device-agent-url`. There is no code integration with Nodra in this repository. Rollout controls listed under Unreleased in the [CHANGELOG](CHANGELOG.md) are on `main`, not in a release.

## Documentation

| Topic | Pages |
|---|---|
| Start | [Guide](docs/guide.md) · [Tutorial](docs/TUTORIAL.md) · [Troubleshooting](docs/TROUBLESHOOTING.md) |
| Operate | [Deployment](docs/DEPLOYMENT.md) · [Production](docs/PRODUCTION.md) · [Rollout safety](docs/ROLLOUT_SAFETY.md) |
| Reference | [Architecture](ARCHITECTURE.md) · [OpenAPI](docs/openapi.yaml) · [OTA contract](docs/OTA_CONTRACT.md) |
| Project | [Changelog](CHANGELOG.md) · [Product plan](docs/PRODUCT_PLAN.md) · [Security](SECURITY.md) |

## Donate

It is free to evaluate for 60 days (no production use), and free for your own internal operations on up to 3 nodes, production included, under the [Free Use Addendum](FREE-USE-ADDENDUM.md). Other use needs a commercial license (sales@zyvor.dev). If it helps you, you can donate any amount you like: <https://rzp.io/rzp/utwdYh3>. A donation is voluntary and supports development and maintenance. It is not a purchase: it buys no support, SLA, features, priority or license, and it is not tax-deductible (Zyvor AI Labs Private Limited is a company, not a charity). Zyvor Enterprise (supported releases, SLAs, a named contact and enterprise features) is separate: [sales@zyvor.dev](mailto:sales@zyvor.dev).

<a id="license-and-support"></a>

## License

**Free, with no order** ([Fleet Free Use Addendum](FREE-USE-ADDENDUM.md)): evaluate on any number of nodes for 60 days (no production use), or run up to 3 nodes, production included. This applies where other text here says a paid order is needed.

Fleet is source-available under the **[Zyvor Production Licence v2.0](LICENSE)** (SPDX `LicenseRef-Zyvor-Production-2.0`, also in [LICENSES/](LICENSES/LicenseRef-Zyvor-Production-2.0.txt); see [NOTICE](NOTICE)). Under the [Free Use Addendum](FREE-USE-ADDENDUM.md), evaluation is free for 60 days on any number of nodes (no production use), and use on up to 3 nodes for your own internal operations, production included, is free; beyond that a paid Order is needed.

**Zyvor Enterprise** adds what production teams ask for: supported releases, deployment and upgrade guidance, priority incident triage, a named technical contact and 24x7 critical intake. Plans and terms: [docs/SUBSCRIPTION-MODEL.md](docs/SUBSCRIPTION-MODEL.md) · [Pricing](https://zyvor.dev/pricing?utm_source=github&utm_medium=fleet&utm_campaign=readme_license) · [Buy / get a quote](https://zyvor.dev/buy) · [sales@zyvor.dev](mailto:sales@zyvor.dev). Support from USD 8-18 per device per year (INR 793-1,784 incl. GST in India), USD 5,000 (INR 495,600) annual minimum; buy / get a quote at [zyvor.dev/buy](https://zyvor.dev/buy). Orders of USD 5,000 or more and quotes are invoiced in USD through Skydo.

See [SECURITY.md](SECURITY.md) and [CONTRIBUTING.md](CONTRIBUTING.md).
