# DMS Wings Changelog

## 1.13.6-dms.1 - 2026-12-04

- Reconciled upstream `v1.13.6` (`4ff4cae99a0c84c3823013ec91d381701d232a2d`)
  with deployed DMS source `3eccf5c9fafdb87538ae27984cf2c57ee3e39783`.
  Upstream fixes parser/error handling, archive/file/download/SFTP denylist
  enforcement and boot-aware file, backup, upload and transfer token revocation.
- Retained all five DMS patches byte-for-byte, Go `1.27.4`, Brotli `1.2.7`,
  compress `1.20.2`, x/net `0.62.0` and the glibc-bearing runtime. GPU, managed
  network, resource no-op, CPU-burst and cgroup OOM policies are unchanged.
- Added standalone `Dockerfile.dms`, mandatory revision/version/base guards,
  input checksums and source checks. The upstream Dockerfile stays unchanged;
  upstream workflows are retained only as inactive provenance.
- Materialized the public ZIP test fixture from pinned upstream Git bytes;
  its SHA-256 matches the historical LFS object identifier.
- Source preparation does not establish a published or deployed image.

## 1.13.5-dms.3 - 2026-11-20

- Ignored the unsupported OOM-disable flag for cgroup-v2 resource comparisons,
  including requested `true` with a `null` Docker HostConfig value. The prior
  comparison incorrectly replayed memory/swap limits for that case.
- Added the complete OOM pointer/value matrix, real resource-change checks and
  a source-compiled read-only projection fixture. Cgroup-v1 OOM behavior,
  CPU-burst reconciliation, dependencies and the upstream pin are unchanged.

## 1.13.5-dms.2 - 2026-11-20

- Updated Brotli to `1.2.7`, compress to `1.20.2`, and x/net to `0.62.0` after
  reviewing the source call graph and current Go vulnerability records.
- Avoided Docker live-resource updates when every mutable Wings-owned request
  field already matches HostConfig, respecting zero/unset and pointer semantics.
  Identical startup/Panel synchronization no longer reapplies swap limits to
  an existing game container. Genuine resource changes retain their update path.
- Reconciled CPU burst independently on the resource no-op path, retaining
  burst-only policy changes without rewriting an already-correct value.
- Kept the prior resource-update path for explicit cgroup-v1 OOM requests,
  because HostConfig cannot prove the effective live OOM policy there.
- Added mocked Docker inspect/update regressions and CPU-burst policy tests.
  The upstream pin, GPU/network behavior, node credentials and runtime base are
  unchanged. An earlier kernel override reset requires separate operator repair.

## 1.13.5-dms.1 - 2026-11-19

- Refreshed upstream to `v1.13.5` (`3236480d078c09b823b8a8f21dab76c4029608a5`),
  including the `v1.13.4` security fixes disclosed on 2026-11-15.
- Replayed exact-UUID shared GPU assignment, cached telemetry, verified-only
  attribution, and fail-closed managed network profiles against the new source.
- Pinned the DMS Go toolchain and digest-pinned Docker builder to Go `1.27.4`;
  retained the glibc-bearing Distroless runtime and mandatory exact DMS revision.
- Preserved the existing node configuration. Image updates must not rerun
  `wings configure`, because upstream now replaces manually specified mounts.

## 1.13.1-dms.3 - 2026-07-25

- Added the admin-selected `sentinel-private-v1` managed-network profile.
- The profile resolves only to the labeled, internal `dms-sentinel-private`
  bridge and fails server startup when the network, labels, internal flag, or
  IPAM contract differs.
- Added managed-network readiness to `/api/system?v=2`; shared GPU behavior
  remains unchanged from `1.13.1-dms.2`.
- Release-readiness amendment (2026-07-27): added the managed-network
  implementation to the replayable DMS patch series and made upstream refreshes
  stage the complete patch replay before replacing the vendored subtree.

## 1.13.1-dms.2 - 2026-07-23

- Switched the final image from Distroless static to the digest-pinned Distroless
  base runtime so NVIDIA's utility hook can execute the host-provided
  `nvidia-smi` binary and expose live telemetry.
- Kept the runtime shell-less and retained utility-only NVIDIA capabilities.

## 1.13.1-dms.1 - 2026-07-20

- Added optional exact-UUID, shared NVIDIA GPU configuration for child containers.
- Kept unassigned containers on the existing default runtime path.
- Added one cached, node-wide `nvidia-smi` collector with fixed commands, bounded output, two-second timeouts, and stale-sample rejection.
- Added host-available memory and GPU inventory to `/api/system?v=2`.
- Added shared-device GPU data to resource events and verified-only per-server PID attribution.
- Added deterministic Docker HostConfig tests, same-device sharing coverage, no-GPU compatibility, stale telemetry tests, and attribution failure coverage.

The fork intentionally does not enforce VRAM quotas, admission scheduling, workload preemption, or automatic container termination.
