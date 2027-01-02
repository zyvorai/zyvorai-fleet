# Changelog

## Unreleased

## 0.4.0 — 2027-01-02

### Rollout controls round 3 (see docs/RESEARCH.md)

- **Behaviour change:** creating a rollout whose sites belong to an unfinished rollout (running, scheduled, paused or pending approval, with overlapping time windows) now returns `409` with the conflicting rollouts. `conflictPolicy` selects `reject` (default), `supersede` (abort the older ones) or `allow` (previous behaviour). `retry` of a failed rollout is refused the same way. Plans report `conflicts`.
- Healthy soak: `minHealthySeconds` (max 86400). An activated site completes only after staying applied without reporting the revision failed, confirmed by a heartbeat at least that long after it was first healthy; `soakingSites` and `rollout.site_unhealthy` report progress.
- Change freezes: `GET|POST /api/v1/freezes`, `DELETE /api/v1/freezes/{id}` (admin), `fleetctl freezes|freeze-create|freeze-delete` and a console section. Covered sites are not moved to a new revision; rollouts report `heldSites`, `heldByFreeze` and `rollout.held`. Admin-only `overrideFreeze` with a required reason. A site group used by an unexpired freeze cannot be deleted.
- Ring-ordered waves: `ringLabel` and `ringOrder` run the rollout ring by ring; a wave never spans rings, unlisted sites go last, and plans report `rings`.
- Per-site status: `GET /api/v1/rollouts/{id}/sites` and `fleetctl rollout-sites ID [json]`.
- Fix: a heartbeat describing the attempt that a retry had just replaced could consume that retry. After a retry, failure reports are ignored until the site has synced again.
- Tests: end-to-end tests drive the real agent against the real control plane (re-apply after a server-side retry, retry exhaustion, stale report, soak); fleetctl commands are tested against the real handler.
- Fix: `TestAPITokenScopesAndNoCSRFCookieRequirement` no longer uses a 2s client timeout, and the webhook test no longer sleeps or waits only 2s.
- `make qualify` allows 30 minutes for each Go step and the live smoke (was 2 to 5), and `scripts/live-smoke.py` allows 60 seconds per request and wait (was 1 to 15); both timed out on a loaded host.
- CI: Pages deploy split into build and deploy jobs (the last deploy failed with `No artifacts named "github-pages"` right after a successful upload). Node 24 to 26 (LTS), Python 3.14 to 3.15. Go 1.27.4, the Alpine 3.24 build image, GitHub Actions majors, govulncheck, kubeconform, mkdocs and mkdocs-material were already the latest releases on 2026-11-25; the module still has no third-party dependencies.

### Rollout controls round 2 (see docs/RESEARCH.md)

- Convergence report: `GET /api/v1/convergence[?revisionId=]` and `fleetctl convergence [REV] [json]` (targeted, applied, failed, pending, offline, stale, converged percent; site ids for a single revision).
- `maxFailurePercent` failure budget (share of all target sites) alongside `maxFailures`.
- `siteRetries` (max 10) and `retryDelaySeconds`: failed or timed-out sites are retried before they count; `rollout.site_retry` events and `retries` on the rollout.
- `dailyWindow` (UTC `HH:MM-HH:MM`, may wrap midnight) gates when new waves start.
- `POST /api/v1/rollouts/{id}/advance`, `fleetctl rollout-advance` and a console button start the next wave immediately.
- softprops/action-gh-release v2 to v3 (major; Node 24 runtime, inputs used by release.yml unchanged, verified from its release notes). All other actions, Go 1.27.4, mkdocs and mkdocs-material were already at their latest releases on 2026-11-24; the module has no third-party dependencies.
- Console rollout form and cards show the new controls; OpenAPI, ROLLOUT_SAFETY and RESEARCH updated.

### Rollout safety (research-driven, see docs/RESEARCH.md)

- Per-site apply timeout: `siteTimeoutSeconds` on rollouts (0 or 30..604800). A site that has not applied the revision in time is failed, counted against `maxFailures`, listed in `timedOutSites` and emits `rollout.site_timeout`; a late apply clears it. Fixes strict waves stalling forever on an offline site. Clock restarts on resume and retry.
- Canary wave: `canarySize` sizes the first wave only; plan reports the resulting wave count.
- Revision diff: `GET /api/v1/revisions/diff?from=&to=`, `fleetctl revision-diff`, and a per-current-revision `changes` summary in `POST /api/v1/rollouts/plan` and the console plan preview. Changed fields are reported by name only, never values.
- Revision content digest (`sha256:`) computed at creation, backfilled for older revisions at read time, verified by the agent before caching and before reconciling (also offline). Mismatch is refused and reported as `revision.digest_mismatch`. Rollout requests may pin `revisionDigest` (409 on mismatch). Integrity only, not a signature.
- Docs: `docs/ROLLOUT_SAFETY.md`, `docs/RESEARCH.md`; OpenAPI, ARCHITECTURE, README updated.

### Toolchain and pin upgrades

- Go directive 1.27.0 to 1.27.4; CI test job now runs a matrix of the pinned 1.27.4 floor and newest stable Go.
- Dockerfile: build stage golang:1.27-alpine3.24 (tag verified on Docker Hub), runtime distroless static-debian13:nonroot (manifest verified on gcr.io).
- GitHub Actions: checkout v7 (was v4 in ai-review/docs/pages), setup-python v7 (was v5 in soak), setup-buildx v4, build-push v6 to v7, setup-helm v5, download-artifact v7 to v8, cosign-installer v4. Node 22 to 24, Python 3.13 / 3.x to 3.14. govulncheck v1.8.0 to v1.10.0 and kubeconform pinned at v0.8.0 (both from proxy.golang.org).
- docs: requirements-docs.txt floors mkdocs>=1.6.1, mkdocs-material>=9.8.2 (current PyPI).
- Held back earlier (not in the verified list, left as is): github/codeql-action v4, softprops/action-gh-release v2, actions/upload-artifact v7. No 1.26.x matrix leg: go.mod requires 1.27.4, so such a leg would only auto-switch toolchains. mkdocs was not built locally (no pip installs on this host), so the docs pin bump is unexercised until CI.
- Repo own image tag (0.3.0 in Helm/k8s) deliberately untouched.

- `fleetctl status` prints the Cilium-style logo, site/rollout health, and feature rows. `fleetctl status json` is the raw dashboard.
- `make help`, `make ci`, `make status`, and `make deploy-remote H=<host> U=<user>`.

- HA design doc (`docs/HA.md`) plus short soak CI harness:
  `scripts/ci/soak-short.sh`, optional `scripts/ci/soak.sh` /
  `scripts/ci/soak-check.py`, scheduled `.github/workflows/soak.yml`.
  These prove single-writer reconnect under WAN/disk pressure — **not**
  multi-writer HA (still design-only).

- Docs refresh: QUALIFICATION/LAB/FAQ/PRODUCTION reflect signed ops + non-demo
  lab posture; multi-site soak / HA still open.

- Lab production hardening + signed ops/WAN drills (2026-09-14).

- Signed lab ops checklist (backup/TLS/single-replica); document production maturity.

- GitHub CI lab substitutes: compose smoke, HTTPS TLS smoke, backup/restore,
  container build, govulncheck, and suite-ci qualify markers.

## 0.3.0 — 2026-09-14

OTA contract, production qualification scaffolding, Cosign on release
`SHA256SUMS`, and operations surfaces aligned with packaging **0.3.0**
(Helm/k8s/OpenAPI/image tags).


### Added

- Control-plane state backup/restore scripts (`scripts/backup-state.sh`,
  `scripts/restore-state.sh`) plus `scripts/restore-drill.sh` for a local
  checksum round-trip against `--data` / `ZYVOR_FLEET_DATA`.
- Zyvor OTA adapter contract on the control plane:
  `GET /v1/devices/{device_id}/assignment`, `POST /v1/devices/{device_id}/events`,
  digest-bound device tokens, and operator APIs under `/api/v1/ota/...`
  (see `docs/OTA_CONTRACT.md`).
- `make qualify` software matrix + `docs/QUALIFICATION.md` /
  `docs/PRODUCTION.md` + `evidence/qualification/`.
- Release workflow Cosign-signs unified `SHA256SUMS`; Helm/k8s image tags
  locked to **0.3.0**.
- Site maintenance/cordon mode (`PATCH /api/v1/sites/{id}` with
  `maintenance`/`maintenanceReason`): a serviced site keeps reconciling its
  last accepted desired state locally but is excluded from new rollout
  plans unless an operator passes `includeMaintenance` as an explicit
  break-glass override. Rollout plan/create responses report
  `maintenanceExcluded` so operators can see what was filtered.
- Scoped API bearer tokens (`zf_api_...`, `GET|POST /api/v1/api-tokens`,
  `DELETE /api/v1/api-tokens/{id}`) so CI/GitOps automation can authenticate
  with `read`, `sites:write`, `rollouts:write` or `admin` scopes instead of
  a shared human password or browser session. Only a SHA-256 digest is
  persisted; the plaintext token is returned once at creation, and a role
  ceiling still applies on top of the scope check.
- HMAC-SHA256 signed outgoing webhooks (`GET|POST /api/v1/webhooks`,
  `DELETE /api/v1/webhooks/{id}`, `POST /api/v1/webhooks/{id}/test`) with
  exact/prefix event-kind filters, a durable per-webhook delivery cursor,
  and delivery-health tracking (last delivery time, last error,
  consecutive failures).
- Bounded mutation audit trail (`GET /api/v1/audit`): the most recent 5,000
  human/API-token mutation requests, recording actor, method, path,
  response status, remote IP and timestamp — without request bodies,
  credentials, agent heartbeat traffic, or login/logout.
- `fleetctl` support for all of the above (`site-maintenance`,
  `api-token-create`, `api-tokens`, `webhooks`, `audit`) plus matching
  web-console controls (site maintenance toggle, automation API tokens,
  signed webhooks, and a mutation audit table under Settings).
- `POST /api/v1/sites/{id}/commands` and `GET /api/v1/sites/{id}/commands`:
  wired up the previously-dead ad-hoc command subsystem. The agent-side
  handling for `inventory.refresh` and `agent.ping` (sync delivery, ack)
  already existed with no way to actually create one; now an admin or
  operator can trigger either from a site's detail drawer ("Ping agent" /
  "Refresh inventory" under a new Diagnostics section), see the result
  once the agent acks it, and `state.Commands` is capped at 500 entries.

### Web console

- Full visual redesign of the embedded web console: light theme by default,
  toggleable dark theme (proper Apple-system dark colors, not just an
  inverted palette), collapsible sidebar, and a two-step (email, then
  password) sign-in flow with a "remember this device" option.
- Settings page integrations, operator management and enrollment-token
  actions are now fully wired end-to-end (enable/disable and configure an
  integration, edit/delete an operator, revoke a token) — these existing
  backend endpoints previously had no UI affordance.
- Added a "Delete site" action to the site detail drawer and a "Remove"
  action on dynamic site groups, closing the last unreachable-from-the-UI
  admin actions (`DELETE /api/v1/sites/{id}`, `DELETE
  /api/v1/site-groups/{id}`).
- Mobile sidebar drawer now has a dimming backdrop that's tappable to
  dismiss, instead of opening with no scrim.
- Added `aria-label`s to all modal/drawer close buttons.

### Fixed

- Empty API list responses (Go's `nil` slice serializes as JSON `null`)
  were crashing the Rollouts and Events pages; normalized once at the
  client's `api()` boundary instead of guarding every call site.
- `GET /api/v1/enrollment-tokens` returned untagged, capitalized JSON keys
  inconsistent with every other endpoint; added proper `json:` tags.
- `PATCH /api/v1/users/{id}` allowed an admin to demote their own account
  away from admin even when other admins existed; blocked explicitly.

### Testing

- Added test coverage for `internal/agent`'s reconciliation loop
  (`runner.go`) — previously untested despite being the offline-autonomy
  core the product is named for. Covers first-enrollment, the
  local-autonomy reconciliation path when the control plane is
  unreachable, reconnect handling, the desired-revision mismatch
  fail-closed guard, unsupported-command acking, and revision
  apply/fail/dedup behavior.

### Deployment

- Added the safe subset of systemd sandboxing directives to the edge
  agent's unit file (`ProtectHome`, `ProtectKernelTunables`,
  `ProtectControlGroups`, `MemoryDenyWriteExecute`, etc.), documenting why
  `ProtectSystem`/capability restrictions are deliberately left to the
  operator since runtime adapters need real local privilege.
- Added resource requests/limits to the Helm chart's agent DaemonSet.

### Project

- Repository and Go module path renamed from `zyvor-fleet` to
  `github.com/zyvorai/fleet`.

## 0.2.0 — 2026-09-06

Production-safety and fleet-operations release.

### Added

- Dynamic site groups with label selectors and pinned members.
- Rollout planning endpoint with target, offline-site and wave counts.
- Strict wave rollouts with configurable inter-wave pauses and failure budgets.
- Approval gates, scheduled start/end windows, pause/resume/abort/retry controls.
- Manual rollback and automatic rollback to captured previous revisions.
- Runtime plus HTTP/TCP workload health probes reported per site.
- Degraded site state and automatic transition from degraded to offline autonomy.
- Prometheus-format `/metrics` endpoint.
- Site metadata/label editing and rollout-safe site deletion protection.
- `fleetctl` group, rollout-plan and rollout lifecycle commands.
- Tagged multi-architecture GHCR image publishing with SBOM/provenance metadata.
- Apple-inspired rollout safety UI with dynamic groups, plan preview, health state and rollback controls.
- Container managed-spec fingerprints covering image, command, environment and ports.

### Security and durability

- Existing sessions are revoked when a user's password changes.
- Session signatures require canonical Base64URL HMAC encoding.
- Control-plane and agent state writes fsync the file and parent directory after atomic rename.
- The agent rejects a cached revision whose body does not match the desired revision ID.
- Repeated persistent workload failures are event-deduplicated locally.
- K3s reconciliation skips unchanged manifest writes.

## 0.1.0 — 2026-09-06

Initial Apache-2.0 release baseline.

### Added

- `fleetd` control plane with embedded Apple-inspired Zyvor web console.
- PBKDF2 password login, signed cookie sessions, admin/operator/viewer authorization and user administration APIs.
- Restricted enrollment tokens exchanged for independent site identities.
- `fleet-agent` inventory, heartbeat, pull sync, full desired-revision cache and local event journal.
- Offline drift reconciliation with typed systemd, container, k3s and opt-in QEMU adapters.
- Declarative revisions and gated wave rollouts.
- `fleetctl` administrative CLI.
- Docker Compose, systemd, raw Kubernetes, Kustomize and Helm deployment assets.
- Unit/integration/race tests, CodeQL, build/release workflows and OpenAPI documentation.
