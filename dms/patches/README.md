# DMS Wings patch series

Patches are applied lexically by `../refresh-upstream.ps1` using `git apply
-p2`. The two leading path components are the patch-generation snapshot names
(`a/upstream` and `b/patched`).

Current series:

1. `0001-dms-shared-gpu-runtime-and-telemetry.patch`
2. `0002-dms-managed-network-profiles.patch`
3. `0003-dms-resource-noop-preservation.patch`
4. `0004-dms-security-dependencies.patch`
5. `0005-dms-v2-unsupported-oom.patch`

The unchanged historical series was generated against `v1.13.5` at
`3236480d078c09b823b8a8f21dab76c4029608a5` and is replayed against `v1.13.6`
at `4ff4cae99a0c84c3823013ec91d381701d232a2d`. Patch headers preserve their
original provenance. The first patch also pins the DMS Go
toolchain to `1.27.4`; the second retains replay provenance and managed networks.
The third preserves effective cgroup overrides on identical resource sync,
keeps genuine live resource updates and separately reconciles CPU burst policy.
The fourth updates Brotli, compress and x/net to compatible patched versions;
it leaves the Docker SDK and the Go toolchain unchanged.
The fifth ignores both values of Docker's unsupported cgroup-v2 OOM-disable
flag, and adds exact resource-projection fixture tests.

The refresh script applies this series to a clean, verified upstream checkout
before it copies any file into the vendored tree. The complete result is tracked
in `../replayed-files.txt`, including files created only by DMS patches. That
manifest lets the next refresh remove stale patch-created files before copying
the new replay, while `../upstream-files.txt` continues to describe the pristine
upstream snapshot. Workflow paths use upstream names; standalone refresh maps
them to `../upstream-workflows` without activating them. Documentation/version/
build overlays are reviewed separately from runtime patch replay.

Regenerate a patch from clean upstream and patched trees, verify every patch in
lexical order with `git apply --check --whitespace=error-all -p2`, and prove that
all files in `../replayed-files.txt` match a fresh replay as canonical Git blobs
before replacing an existing patch. Run the full Linux Go race suite afterward.
