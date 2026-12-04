# DMS Wings build and release checks

Use an immutable Git archive of the reviewed standalone commit. Do not send a
developer checkout, credentials, node configuration or production mounts.
`Dockerfile.dms` refuses a missing revision, different version or substituted
base pins, and checks exact module/source input hashes. Root `Dockerfile` is
upstream provenance and is not the DMS release recipe.

```powershell
python -B dms/verify-source.py
python -B dms/test_source_contract.py -v
```

Use the exact Go image from `Dockerfile.dms` in an owned Linux fixture. Run
`go version`, `go test -p 4 -race ./...` and `go vet ./...` with
`GOTOOLCHAIN=local`, `GOMAXPROCS=4`, at most 4 CPUs, 6 GiB and 256 PIDs.
The race suite needs the fixture's C compiler. Record compiler installation,
dependency download, raw logs, exits and image/module/context identities.
Windows checks do not establish Linux test results.

After checks, use the existing admitted builder and a fresh output path:

```sh
docker buildx build --platform linux/amd64 --file Dockerfile.dms \
  --build-arg DMS_REVISION=<reviewed-40-character-Git-commit> \
  --build-arg WINGS_VERSION=1.13.6-dms.1 \
  --provenance=mode=max --sbom=true \
  --output type=oci,dest=<new-owned-output.tar> <exact-archive-context>
```

This describes build inputs, not publication. The Go `1.27.4` builder downloads
exactly `go.mod`/`go.sum`, with no ambient toolchain upgrade. The glibc-bearing
Distroless runtime retains utility-only NVIDIA support and the existing config
path. Inspect version, architecture, source/revision/base labels, OCI digest
and provenance before registry admission. Never label an uncommitted test
archive as a release commit.

A later rollout needs fresh actual host/container/config/backup observations,
a retained rollback image, one-node canary and game PID/resource/SFTP-key
continuity checks. Restart only the intended Wings service. Do not restart
Docker or game containers, run `wings configure`, or alter credentials, limits,
networking or server activation state. Brief console/SFTP reconnects are
separate from game-process continuity. A build proves no runtime qualification.
