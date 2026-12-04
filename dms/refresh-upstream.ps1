[CmdletBinding(SupportsShouldProcess)]
param(
    [Parameter()]
    [ValidatePattern('^[0-9a-f]{40}$')]
    [string] $Commit = '4ff4cae99a0c84c3823013ec91d381701d232a2d',

    [Parameter()]
    [string] $StagingDirectory,

    [switch] $Apply
)

$ErrorActionPreference = 'Stop'
$WingsRoot = [IO.Path]::GetFullPath((Join-Path $PSScriptRoot '..'))
$ManifestPath = Join-Path $PSScriptRoot 'upstream-files.txt'
$ReplayManifestPath = Join-Path $PSScriptRoot 'replayed-files.txt'
$PatchDirectory = Join-Path $PSScriptRoot 'patches'

# Upstream workflows are provenance, not compute/publication authorization.
function Get-DestinationRelativePath([string] $RelativePath) {
    if ($RelativePath.StartsWith('.github/workflows/', [StringComparison]::Ordinal)) {
        return 'dms/upstream-workflows/' + $RelativePath.Substring(18)
    }
    return $RelativePath
}

if (-not $StagingDirectory) {
    $StagingDirectory = Join-Path ([IO.Path]::GetTempPath()) ("dms-wings-upstream-{0}" -f $Commit.Substring(0, 12))
}
$StagingDirectory = [IO.Path]::GetFullPath($StagingDirectory)

if (Test-Path -LiteralPath $StagingDirectory) {
    throw "Staging directory already exists: $StagingDirectory"
}

git clone --filter=blob:none --no-checkout https://github.com/pterodactyl/wings.git $StagingDirectory
if ($LASTEXITCODE -ne 0) { throw 'Unable to clone Pterodactyl Wings.' }
git -C $StagingDirectory checkout --detach $Commit
if ($LASTEXITCODE -ne 0) { throw "Unable to check out $Commit." }

$ResolvedCommit = (git -C $StagingDirectory rev-parse HEAD).Trim()
if ($ResolvedCommit -ne $Commit) {
    throw "Resolved commit $ResolvedCommit did not match requested commit $Commit."
}

Write-Host "Verified upstream Wings $ResolvedCommit in $StagingDirectory"
if (-not $Apply) {
    Write-Host 'No workspace files changed. Re-run with -Apply after review.'
    return
}

$OldReplayFiles = Get-Content -LiteralPath $ReplayManifestPath |
    Where-Object { $_ -and -not $_.StartsWith('#') }
$NewUpstreamFiles = @(git -C $StagingDirectory ls-files)
if ($LASTEXITCODE -ne 0 -or $NewUpstreamFiles.Count -lt 100) {
    throw 'The staged upstream file manifest is invalid.'
}

Get-ChildItem -LiteralPath $PatchDirectory -Filter '*.patch' | Sort-Object Name | ForEach-Object {
    git -C $StagingDirectory apply --check --whitespace=error-all -p2 $_.FullName
    if ($LASTEXITCODE -ne 0) { throw "Patch check failed: $($_.Name)" }
    git -C $StagingDirectory apply --whitespace=error-all -p2 $_.FullName
    if ($LASTEXITCODE -ne 0) { throw "Patch apply failed: $($_.Name)" }
}

$NewReplayFiles = @(
    git -C $StagingDirectory ls-files --cached --others --exclude-standard |
        Sort-Object -Unique
)
if ($LASTEXITCODE -ne 0 -or $NewReplayFiles.Count -lt $NewUpstreamFiles.Count) {
    throw 'The replayed Wings file manifest is invalid.'
}

if (-not $PSCmdlet.ShouldProcess($WingsRoot, "replace manifest-owned upstream files with $Commit and replay DMS patches")) {
    return
}

foreach ($RelativePath in $OldReplayFiles) {
    $Target = [IO.Path]::GetFullPath((Join-Path $WingsRoot (Get-DestinationRelativePath $RelativePath)))
    if (-not $Target.StartsWith($WingsRoot + [IO.Path]::DirectorySeparatorChar, [StringComparison]::OrdinalIgnoreCase)) {
        throw "Replay manifest path escaped the Wings root: $RelativePath"
    }
    if (Test-Path -LiteralPath $Target -PathType Leaf) {
        Remove-Item -LiteralPath $Target -Force
    }
}

foreach ($RelativePath in $NewReplayFiles) {
    $Source = [IO.Path]::GetFullPath((Join-Path $StagingDirectory $RelativePath))
    $Target = [IO.Path]::GetFullPath((Join-Path $WingsRoot (Get-DestinationRelativePath $RelativePath)))
    if (
        -not $Source.StartsWith(
            $StagingDirectory + [IO.Path]::DirectorySeparatorChar,
            [StringComparison]::OrdinalIgnoreCase
        ) -or
        -not $Target.StartsWith(
            $WingsRoot + [IO.Path]::DirectorySeparatorChar,
            [StringComparison]::OrdinalIgnoreCase
        )
    ) {
        throw "Replayed path escaped an expected root: $RelativePath"
    }
    if (-not (Test-Path -LiteralPath $Source -PathType Leaf)) {
        throw "Replayed source file is missing: $RelativePath"
    }
    $Parent = Split-Path -Parent $Target
    New-Item -ItemType Directory -Path $Parent -Force | Out-Null
    Copy-Item -LiteralPath $Source -Destination $Target -Force
}

[IO.File]::WriteAllLines($ManifestPath, $NewUpstreamFiles, [Text.UTF8Encoding]::new($false))
[IO.File]::WriteAllLines($ReplayManifestPath, $NewReplayFiles, [Text.UTF8Encoding]::new($false))
[IO.File]::WriteAllText((Join-Path $WingsRoot 'UPSTREAM_COMMIT'), "$Commit`n", [Text.UTF8Encoding]::new($false))
Write-Host "Applied upstream $Commit and replayed DMS patches; workflows remain inert. Review DMS documentation/version/build overlays and regenerate reviewed input manifests before tests and a clean build."
