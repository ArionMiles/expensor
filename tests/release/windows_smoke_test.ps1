param([Parameter(Mandatory)][string]$Assets)

$ErrorActionPreference = 'Stop'
$root = Join-Path $PSScriptRoot '..\..'
$installer = Join-Path $root 'install.ps1'
$assetsPath = (Resolve-Path -LiteralPath $Assets).Path
$manifest = Get-ChildItem -LiteralPath $assetsPath -Filter 'expensor_*_checksums.txt'
if (@($manifest).Count -ne 1 -or $manifest.Name -notmatch '^expensor_(.+)_checksums\.txt$') {
    throw 'Expected exactly one checksum manifest.'
}
$version = $Matches[1]
$env:LOCALAPPDATA = Join-Path $env:LOCALAPPDATA 'Expensor smoke test'
$env:PORT = '18083'
$appDir = Join-Path $env:LOCALAPPDATA 'Expensor'
$binary = Join-Path $appDir 'bin\expensor.exe'
$key = Join-Path $appDir 'secret.key'
$config = Join-Path $appDir 'config.toml'

& $installer -Version $version -DownloadRoot $assetsPath
& $binary init
if ($LASTEXITCODE -ne 0) { throw 'Expensor initialization failed.' }
$keyBefore = (Get-FileHash -LiteralPath $key).Hash
$configBefore = (Get-FileHash -LiteralPath $config).Hash
$binaryBefore = (Get-FileHash -LiteralPath $binary).Hash

$badAssets = Join-Path $env:RUNNER_TEMP 'bad-expensor-assets'
New-Item -ItemType Directory -Path $badAssets | Out-Null
Copy-Item -LiteralPath $manifest.FullName -Destination $badAssets
foreach ($zip in Get-ChildItem -LiteralPath $assetsPath -Filter '*.zip') {
    $badZip = Join-Path $badAssets $zip.Name
    Copy-Item -LiteralPath $zip.FullName -Destination $badZip
    [IO.File]::AppendAllText($badZip, 'corrupt')
}
try {
    & $installer -Version $version -DownloadRoot $badAssets
    throw 'Installer accepted a corrupt archive.'
} catch {
    if ($_.Exception.Message -notlike 'Checksum mismatch for *') { throw }
}
if ((Get-FileHash -LiteralPath $binary).Hash -ne $binaryBefore) {
    throw 'A failed update replaced the executable.'
}

& $installer -Version $version -DownloadRoot $assetsPath
& $binary init
if ($LASTEXITCODE -ne 0) { throw 'Expensor reinitialization failed.' }
if ((Get-FileHash -LiteralPath $key).Hash -ne $keyBefore -or
    (Get-FileHash -LiteralPath $config).Hash -ne $configBefore) {
    throw 'Reinstall changed the encryption key or configuration.'
}

function Test-ExpensorStartup {
    param([switch]$RejectUnsafeACL)

    $log = Join-Path $env:RUNNER_TEMP 'expensor-stderr.log'
    $process = Start-Process -FilePath $binary -PassThru -RedirectStandardError $log
    try {
        for ($attempt = 0; $attempt -lt 30; $attempt++) {
            if ($process.HasExited) {
                if ($RejectUnsafeACL -and (Select-String -LiteralPath $log -SimpleMatch 'database path grants unsafe Windows access')) {
                    return
                }
                throw 'Expensor exited during startup.'
            }
            try {
                $baseURL = "http://127.0.0.1:$env:PORT"
                $health = Invoke-WebRequest -UseBasicParsing -Uri "$baseURL/api/health" -TimeoutSec 3
            } catch {
                Start-Sleep -Seconds 1
                continue
            }
            if ($RejectUnsafeACL) { throw 'Expensor opened a database readable by Everyone.' }
            $html = Invoke-WebRequest -UseBasicParsing -Uri "$baseURL/" -TimeoutSec 3
            if ($health.StatusCode -ne 200 -or $html.Content -notlike '*<div id="root"></div>*' -or
                -not (Test-Path -LiteralPath (Join-Path $appDir 'expensor.db'))) {
                throw 'Expensor did not serve the bundled UI and initialize its default database.'
            }
            return
        }
        throw 'Expensor did not become ready.'
    } finally {
        if (-not $process.HasExited) {
            Stop-Process -Id $process.Id -ErrorAction SilentlyContinue
            $process.WaitForExit()
        }
        Get-Content -LiteralPath $log
    }
}

Test-ExpensorStartup
Test-ExpensorStartup

$database = Join-Path $appDir 'expensor.db'
$acl = Get-Acl -LiteralPath $database
$everyone = [System.Security.Principal.SecurityIdentifier]::new('S-1-1-0')
$access = [System.Security.AccessControl.FileSystemAccessRule]::new($everyone, 'Read', 'Allow')
$acl.AddAccessRule($access)
Set-Acl -LiteralPath $database -AclObject $acl
Test-ExpensorStartup -RejectUnsafeACL
