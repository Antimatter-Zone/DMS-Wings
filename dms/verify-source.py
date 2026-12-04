"""Dependency-free source/build preflight; never starts a process or contacts a host."""
import hashlib,json,pathlib,re
ROOT=pathlib.Path(__file__).resolve().parent.parent
UPSTREAM='4ff4cae99a0c84c3823013ec91d381701d232a2d'
VERSION='1.13.6-dms.1'
GO='golang:1.27.4-alpine@sha256:70bd7ddea8b6cbe5d6943cde279d6b67feb10cc924fb9100d1d8757c1575b280'
RUNTIME='gcr.io/distroless/base-debian12@sha256:6f23ea6c3ce8b2a62c92e3b59c076118a366fb470af3fbf7d149bb51b98234ed'
MODULES={'go.mod':'1f6c958ec080e83d58a548aab71c473fe54650b4035af30b88ff8c2271515340','go.sum':'8ab608fcfb5fb847b7500f48cddbf669a29834a8c0f6303f2bae17beb27a00c6'}
PATCHES={'0001-dms-shared-gpu-runtime-and-telemetry.patch':'f5114aafedba671a1d2e16de70146bb9e98bbcf47738c9bd746ca2083be80e88','0002-dms-managed-network-profiles.patch':'f88b9bfbf86a5fa4406345f715d421dce429cb9b25f6a88f0592befc8d6ca0ee','0003-dms-resource-noop-preservation.patch':'a50412501a7e83cdf317842e9c7ac08f5c62a49b276bb8f796ac5755f2f1704f','0004-dms-security-dependencies.patch':'41847471b5ab123e0b89b3ee5e426cb49cfdfa49d931fa2f16ec26b98e10fa83','0005-dms-v2-unsupported-oom.patch':'8ffefd00329afb33e02e3a740ae7a02b973a6475900540dcb8b13c1937c1d309'}
def need(value,code):
    if not value:raise RuntimeError('WINGS_SOURCE_'+code)
def digest(raw):return hashlib.sha256(raw).hexdigest()
def source(root,name):
    p=root/name;need(not p.is_symlink()and p.is_file()and p.resolve().is_relative_to(root.resolve()),'PATH');return p.read_bytes()
def verify(root=ROOT):
    root=pathlib.Path(root);need(source(root,'VERSION')==(VERSION+'\n').encode()and source(root,'UPSTREAM_COMMIT')==(UPSTREAM+'\n').encode(),'VERSION')
    provenance=json.loads(source(root,'dms/source-provenance.json'))
    need(provenance['upstreamCommit']==UPSTREAM and provenance['deployedSourceCommit']=='3eccf5c9fafdb87538ae27984cf2c57ee3e39783'and provenance['newVersion']==VERSION,'PROVENANCE')
    for name,pin in MODULES.items():need(digest(source(root,name))==pin,'MODULE_PIN')
    need(sorted(p.name for p in(root/'dms/patches').glob('*.patch'))==sorted(PATCHES),'PATCH_SET')
    for name,pin in PATCHES.items():need(digest(source(root,'dms/patches/'+name))==pin,'PATCH_PIN')
    go=source(root,'go.mod').decode();need('\ngo 1.26.0\n' in go and '\ntoolchain go1.27.4\n' in go,'TOOLCHAIN')
    for dependency in ['github.com/andybalholm/brotli v1.2.7','github.com/klauspost/compress v1.20.2','golang.org/x/net v0.62.0']:need(dependency in go,'SECURITY_DEPENDENCY')
    docker=source(root,'Dockerfile.dms').decode()
    for text in ['ARG GO_IMAGE='+GO,'ARG RUNTIME_IMAGE='+RUNTIME,'ARG WINGS_VERSION='+VERSION,'DMS_REVISION','sha256sum -c dms/build-inputs.sha256','GOTOOLCHAIN=local','https://github.com/Antimatter-Zone/DMS-Wings',UPSTREAM,'NVIDIA_DRIVER_CAPABILITIES=utility']:need(text in docker,'DOCKER_CONTRACT')
    need('^[a-f0-9]{40}$'in docker and 'test "${WINGS_VERSION}" = "'+VERSION+'"'in docker,'LABEL_GUARD')
    need(digest(source(root,'Dockerfile'))==provenance['upstreamDockerfileSha256'],'UPSTREAM_DOCKERFILE')
    need(not any((root/'.github/workflows').glob('*')),'ACTIVE_UPSTREAM_WORKFLOW')
    for row in provenance['inertUpstreamWorkflows']:need(digest(source(root,row['path']))==row['sha256'],'ARCHIVED_WORKFLOW')
    need(digest(source(root,'server/filesystem/testdata/test.zip'))=='8a889a97771d832b6d1644d3764192ec779674d93eaab4a0f829a4da80efab4a','MATERIALIZED_FIXTURE')
    inputs=json.loads(source(root,'dms/runtime-inputs.json'));need(inputs['schema']=='amz.dms-wings.runtime-inputs.v1','INPUT_SCHEMA')
    actual={p.relative_to(root).as_posix()for p in root.rglob('*.go')if'.git'not in p.parts};expected={n for n in inputs['files']if n.endswith('.go')};need(actual==expected,'GO_INVENTORY')
    for name,pin in inputs['files'].items():need(digest(source(root,name))==pin,'RUNTIME_INPUT')
    lines=source(root,'dms/build-inputs.sha256').decode().splitlines();checks={}
    for line in lines:
        match=re.fullmatch(r'([a-f0-9]{64})  ([A-Za-z0-9_./-]+)',line);need(match is not None and'..'not in match[2].split('/'),'BUILD_CHECKSUM_FORMAT');need(match[2]not in checks,'BUILD_CHECKSUM_DUPLICATE');checks[match[2]]=match[1]
    need(set(inputs['files']).issubset(checks)and all(checks[n]==h for n,h in inputs['files'].items()),'BUILD_INPUT_COVERAGE')
    for name,pin in checks.items():need(digest(source(root,name))==pin,'BUILD_INPUT')
    return {'schema':'amz.dms-wings.source-check.v1','version':VERSION,'upstreamCommit':UPSTREAM,'runtimeInputs':len(inputs['files']),'historicalDmsPatches':5,'activePublicationWorkflows':0,'buildOrHostActionPerformed':False}
if __name__=='__main__':print(json.dumps(verify(),sort_keys=True))
