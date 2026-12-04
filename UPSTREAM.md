# DMS Wings fork provenance

The canonical standalone source is [Antimatter-Zone/DMS-Wings](https://github.com/Antimatter-Zone/DMS-Wings).
This refresh starts from deployed DMS monorepo commit
`3eccf5c9fafdb87538ae27984cf2c57ee3e39783`, subtree
`applications/services/wings`, rather than older standalone defaults.

- Upstream: [pterodactyl/wings v1.13.6](https://github.com/pterodactyl/wings/releases/tag/v1.13.6),
  commit `4ff4cae99a0c84c3823013ec91d381701d232a2d`.
- Previous upstream: `3236480d078c09b823b8a8f21dab76c4029608a5` (`v1.13.5`).
- DMS version: `1.13.6-dms.1`; Go toolchain: `1.27.4`.
- MIT license and root upstream `Dockerfile` retained unchanged.

All 27 upstream changed paths are disjoint from deployed DMS overlays. A clean
replay of the five historical patches verifies the runtime result. Patch files
retain their exact original hashes and headers. Shared GPU, managed-network,
resource no-op, CPU-burst, dependency and cgroup-v2 OOM policies are preserved.
The ZIP test fixture is the real upstream blob with SHA-256 matching its old
LFS object identifier, rather than pointer text.

`dms/source-provenance.json` records source boundaries and workflow hashes.
`dms/upstream-files.txt` and `dms/replayed-files.txt` use upstream path names.
Upstream workflows are mapped byte-for-byte to `dms/upstream-workflows`;
there are no active inherited publication or hosted-compute workflows.

`dms/refresh-upstream.ps1 -Commit <full-commit>` stages a verified checkout.
Its explicit `-Apply` path checks/replays all patches before replacing prior
replay-manifest files. Workflows stay inactive. Review documentation overlays,
version/build pins and input manifests together after refresh. The script does
not regenerate or approve these contracts. Never refresh a production host.

Compare canonical Git blobs and a second clean patch replay, then run the Linux
race suite and vet with the pinned toolchain. DMS release builds use only
[`Dockerfile.dms`](./Dockerfile.dms), the reviewed exact revision and the context
described in [`dms/BUILD.md`](./dms/BUILD.md). The upstream Dockerfile and old
monorepo defaults are not DMS release recipes. Build, publication, canary and
rollout remain separate steps; source preparation proves no deployment.
