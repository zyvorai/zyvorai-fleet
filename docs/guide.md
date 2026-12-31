# Fleet guide

Capabilities, offline behaviour, CLI, desired state, Kubernetes, security and integrations.

[Back to the README](https://github.com/zyvorai/zyvorai-fleet/blob/main/README.md)

## Why Fleet

| When this happens… | Fleet gives you… |
|---|---|
| The WAN to a plant drops and nobody can say what the site is running | The agent caches the complete desired revision (`0600`) and keeps reconciling drift locally; events stay on disk and replay later |
| Managing remote sites means opening an inbound port or a remote shell | Pull-based agents with no inbound management port and no generic server-triggered shell |
| Every site mixes systemd services, containers, k3s and the odd VM | One revision across four typed adapters: `systemd`, `container` (Docker/Podman), `k3s` and opt-in `qemu` |
| A bad change hits every site at once | Strict wave rollouts with approval, windows, failure budgets, pause/resume/abort/retry and rollback |
| A site is being serviced and must not get the next rollout | Site cordons: the site keeps its last accepted state but is excluded from new rollout plans |
| CI needs to drive rollouts without a shared human password | Scoped API tokens (`read`, `sites:write`, `rollouts:write`, `admin`) stored only as SHA-256 digests, plus HMAC-signed webhooks |

![Capabilities at a glance: Declare, Roll out, Site, Operate](ux/readme-capabilities.jpg)

## Capabilities

### Control plane

- Embedded Zyvor console (no CDN) · email/password + PBKDF2 · signed HttpOnly sessions · RBAC
- Enrollment tokens → independent per-site identities
- Live inventory, site cordons, scoped API tokens, HMAC-signed webhooks, bounded audit trail
- Declarative revisions with sha256 content digests, revision diff, dynamic label groups, strict wave rollouts (approval, windows, canary wave, per-site timeout, failure budgets, pause/resume/abort/retry, rollback)
- Prometheus `/metrics` · single-writer atomic JSON persistence · one `fleetd` binary

### Offline-first agent

- Pull-based: no inbound management port on the site
- Complete desired revision cached locally (`0600`)
- Local reconciling continues through WAN loss; events queue and replay
- Per-site bearer identity (enrollment token is not reused)
- No generic server-triggered shell

### Typed runtime adapters

| Kind | Behavior | Safety boundary |
|---|---|---|
| `systemd` | Start/stop a named unit | Validated unit name; `systemctl` only |
| `container` | Run/replace/stop Docker or Podman | Declared image/env/ports/args only |
| `k3s` | Atomically maintain a k3s manifest | Validated name; explicit manifest content |
| `qemu` | Start/stop a basic KVM/QEMU VM | Disabled by default; absolute disk path required |

## Is this for you?

Zyvor Fleet is a small, source-available (Zyvor Production Licence v2.0) site lifecycle/desired-state control plane: declare what should run across systemd/container/k3s/QEMU targets, and a small on-site agent keeps reconciling — including fully offline — with no arbitrary remote shell. It is not a data/event plane (that's Nodra), not a general-purpose config management tool, and not a cloud-vendor device registry.

New here? [`docs/FAQ.md`](FAQ.md) · [`docs/TROUBLESHOOTING.md`](TROUBLESHOOTING.md)

## How it fits together

![The control plane declares; each site keeps going](ux/readme-how-it-works.jpg)

```text
Browser
   │ HTTPS
   ▼
┌──────────────────────────────────────────────┐
│ fleetd                                       │
│ embedded web UI · REST API · rollout engine  │
│ auth / RBAC · single-writer store            │
└──────────────────┬───────────────────────────┘
                   │ outbound pull from sites
         ┌─────────┴─────────┐
         ▼                   ▼
    fleet-agent          fleet-agent
    typed adapters       typed adapters
```

v0.3 is deliberately a **single-writer** control plane. Kubernetes deploys one replica with a `ReadWriteOnce` volume. HA storage is a later milestone.

See [ARCHITECTURE.md](https://github.com/zyvorai/zyvorai-fleet/blob/main/ARCHITECTURE.md) and [docs/V0.3_OPERATIONS.md](V0.3_OPERATIONS.md).

### Offline autonomy

When sync fails:

1. The agent marks the connectivity transition once.
2. The cached revision remains authoritative locally.
3. Typed adapters continue drift reconciliation.
4. Events stay on disk.
5. When the control plane returns, queued events replay through the next heartbeat.
6. Any newer desired revision is then reconciled.

No cloud/control-plane call is necessary to keep the last accepted desired state alive.

## Desired-state example

```json
{
  "name": "Factory stack 2026.09",
  "notes": "Promote edge API and maintain time sync",
  "workloads": [
    {"kind": "systemd", "name": "chronyd", "state": "running"},
    {
      "kind": "container",
      "name": "edge-api",
      "state": "running",
      "image": "ghcr.io/example/edge-api:1.4.0",
      "ports": ["8081:8080"]
    },
    {
      "kind": "k3s",
      "name": "local-inference",
      "state": "running",
      "manifest": "apiVersion: apps/v1\nkind: Deployment\n..."
    }
  ]
}
```

Create the revision in the UI, target sites or a dynamic group, preview the rollout plan, set wave/failure/approval/window policy and start. A strict wave does not advance until every site in the active wave has reported success or failure.

## Kubernetes

```bash
helm upgrade --install zyvor-fleet ./deploy/helm/zyvor-fleet \
  --namespace zyvor-fleet --create-namespace \
  --set admin.password='CHANGE_ME' \
  --set sessionSecret="$(openssl rand -base64 48)"

# Optional in-cluster node agent
helm upgrade --install zyvor-fleet ./deploy/helm/zyvor-fleet \
  --namespace zyvor-fleet --create-namespace \
  --set admin.password='CHANGE_ME' \
  --set sessionSecret="$(openssl rand -base64 48)" \
  --set agent.enabled=true \
  --set agent.enrollmentToken='YOUR_TOKEN'
```

Ordinary remote edge boxes: install `fleet-agent` on the site, not as a DaemonSet. Raw manifests: `kubectl apply -k deploy/kubernetes` (copy `secret.example.yaml` first).

Compose demo: `docker compose up --build` (control plane + two simulated sites).

## Security

- Explicit admin password for production bootstrap; session secret 32+ bytes
- HttpOnly + SameSite Strict cookies; scoped bearer tokens as SHA-256 digests only
- HMAC-SHA256 signed webhooks; bounded audit trail without request bodies
- State files `0600`; login throttling; CSP denies third-party scripts
- No arbitrary shell workload type; QEMU opt-in (`ZYVOR_FLEET_ALLOW_QEMU=1`)

See [SECURITY.md](https://github.com/zyvorai/zyvorai-fleet/blob/main/SECURITY.md).

## Testing

```bash
make check && make test-race && make live-smoke && make qualify
```

CI: formatting, `go vet`, race tests, JS syntax, all binaries — plus rollout lifecycle, health gates, rollback/retry, and typed adapter drift.

## Part of the Zyvor stack

Zyvor already has strong point products. Fleet is the **site lifecycle and desired-state layer** that connects them.

| Product | Role next to Fleet |
|---|---|
| **[Device Agent](https://github.com/zyvorai/zyvor-device-agent)** | Ships today: opt-in `-device-agent-url` merges hardware metadata into Fleet heartbeats |
| **[Zyvor OTA](https://github.com/zyvorai/ota)** | Ships today: Fleet serves the OTA device assignment and events contract |
| **[Nodra](https://github.com/zyvorai/nodra)** | Pairs with Fleet as the optional edge-data plane (architectural; no code integration in this repo) |
| **[Yard](https://github.com/zyvorai/yard)** | Ops console whose Fleet connector pulls sites, rollouts and OTA devices ([edge-stack suite](https://github.com/zyvorai/edge-stack)) |

The wider platform relationships, as Fleet sees them:

| Product | Owns | Fleet relationship |
|---|---|---|
| **Nodra** | MQTT/HTTP edge ingress, store-and-forward, twins, local routes | Optional edge-data plane |
| **Zyvor Relay** | Durable operational action/ack/verify workflow | Optional action bus |
| **PacketWolf** | eBPF network intelligence | Optional network health/policy evidence |
| **Argus** | Application assurance | Optional post-rollout verification |
| **Zynera** | GPU/inference operations | Optional edge AI plane |
| **HyperCluster** | Kubernetes cluster lifecycle | Fleet can coordinate site-level promotion |
| **IronWolf** | Bare-metal lifecycle | Fleet can represent/target the resulting sites |
| **Zyrion / Machina** | VM operations | Fleet handles cross-site desired-state rollout |

Fleet intentionally does **not** reimplement Nodra's device/event data plane or Fabric's private-cloud VM control plane.

→ [zyvor.dev](https://zyvor.dev)

## Gateway API (optional, Setura)

As an alternative to the Ingress, the chart can expose the service through a Gateway API
`Gateway` and `HTTPRoute` served by [Setura](https://github.com/zyvorai/zyvor-setura-gateway).
Install the controller once per cluster, then switch the chart over:

```sh
setura gateway install --image ghcr.io/zyvorai/zyvor-setura-gateway:0.10.0 --namespace setura-system | kubectl apply -f -
helm upgrade --install RELEASE CHART_PATH --set gateway.enabled=true --set ingress.enabled=false
```

Hosts and paths come from the `ingress` values. Set `gateway.tls.enabled=true` and
`gateway.tls.secretName` to add an HTTPS listener. `gateway.enabled` defaults to `false`.
