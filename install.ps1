#Requires -Version 5.1
[CmdletBinding()]
param(
    [ValidatePattern('^v[0-9]+\.[0-9]+\.[0-9]+(?:-[0-9A-Za-z.-]+)?(?:\+[0-9A-Za-z.-]+)?$')]
    [string]$Version,
    [string]$DownloadRoot
)

$ErrorActionPreference = 'Stop'
if ($env:OS -ne 'Windows_NT' -or -not $env:LOCALAPPDATA) {
    throw 'The Expensor installer requires Windows and LOCALAPPDATA.'
}

$architecture = $env:PROCESSOR_ARCHITEW6432
if (-not $architecture) {
    $architecture = $env:PROCESSOR_ARCHITECTURE
}
switch ($architecture) {
    'AMD64' { $arch = 'amd64' }
    'ARM64' { $arch = 'arm64' }
    default { throw "Unsupported Windows architecture: $architecture" }
}

if (-not $Version) {
    if ($DownloadRoot) {
        throw 'Specify -Version when using a custom download location.'
    }
    $release = Invoke-RestMethod -UseBasicParsing -Uri 'https://api.github.com/repos/ArionMiles/expensor/releases/latest'
    $Version = $release.tag_name
}
if (-not $DownloadRoot) {
    $DownloadRoot = "https://github.com/ArionMiles/expensor/releases/download/$Version"
}

function Get-ReleaseFile {
    param([string]$Name, [string]$Destination)

    if ($DownloadRoot -match '^https://') {
        Invoke-WebRequest -UseBasicParsing -Uri "$($DownloadRoot.TrimEnd('/'))/$Name" -OutFile $Destination
    } else {
        Copy-Item -LiteralPath (Join-Path $DownloadRoot $Name) -Destination $Destination
    }
}

$archive = "expensor_${Version}_windows_$arch.zip"
$manifest = "expensor_${Version}_checksums.txt"
$installDir = Join-Path $env:LOCALAPPDATA 'Expensor\bin'
$executable = Join-Path $installDir 'expensor.exe'
$temp = Join-Path ([IO.Path]::GetTempPath()) "expensor-$([Guid]::NewGuid())"
$stagedExe = Join-Path $installDir ".expensor-$([Guid]::NewGuid()).exe"

try {
    New-Item -ItemType Directory -Path $temp | Out-Null
    $manifestPath = Join-Path $temp $manifest
    $archivePath = Join-Path $temp $archive
    Get-ReleaseFile -Name $manifest -Destination $manifestPath
    $entryPattern = '^[0-9a-fA-F]{64}\s+' + [Regex]::Escape($archive) + '$'
    $entries = @(Select-String -LiteralPath $manifestPath -Pattern $entryPattern)
    if ($entries.Count -ne 1) {
        throw "Expected exactly one SHA-256 entry for $archive."
    }

    Get-ReleaseFile -Name $archive -Destination $archivePath
    if ((Get-FileHash -LiteralPath $archivePath -Algorithm SHA256).Hash -ne $entries[0].Line.Substring(0, 64)) {
        throw "Checksum mismatch for $archive."
    }

    $extractDir = Join-Path $temp 'extracted'
    Expand-Archive -LiteralPath $archivePath -DestinationPath $extractDir
    New-Item -ItemType Directory -Force -Path $installDir | Out-Null
    Copy-Item -LiteralPath (Join-Path $extractDir 'expensor.exe') -Destination $stagedExe
    if ([IO.File]::Exists($executable)) {
        [IO.File]::Replace($stagedExe, $executable, [NullString]::Value)
    } else {
        [IO.File]::Move($stagedExe, $executable)
    }
    Write-Output "Installed Expensor to $executable"
} finally {
    Remove-Item -LiteralPath $stagedExe, $temp -Recurse -Force -ErrorAction SilentlyContinue
}
