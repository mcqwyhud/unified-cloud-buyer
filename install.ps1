param(
    [string]$Version = "latest",
    [string]$InstallDir = (Join-Path (Get-Location).Path "ust")
)

$ErrorActionPreference = "Stop"
$InstallDir = [System.IO.Path]::GetFullPath($InstallDir)
$architecture = [System.Runtime.InteropServices.RuntimeInformation]::OSArchitecture.ToString()
switch ($architecture) {
    "Arm64" { $arch = "arm64" }
    "X64"   { $arch = "x64" }
    default { throw "Unsupported Windows architecture: $architecture" }
}

$repo = "mcqwyhud/unified-service-tool"
if ($Version -eq "latest") {
    $release = Invoke-RestMethod -UseBasicParsing -Uri "https://api.github.com/repos/$repo/releases/latest"
} else {
    $release = Invoke-RestMethod -UseBasicParsing -Uri "https://api.github.com/repos/$repo/releases/tags/$Version"
}
$asset = "ust-$($release.tag_name)-windows-$arch.zip"
$package = $release.assets | Where-Object { $_.name -eq $asset } | Select-Object -First 1
if (-not $package -or -not $package.browser_download_url) { throw "Release $($release.tag_name) is missing $asset." }

$temp = Join-Path ([System.IO.Path]::GetTempPath()) ([guid]::NewGuid().ToString())
New-Item -ItemType Directory -Path $temp | Out-Null
try {
    $archive = Join-Path $temp $asset
    Invoke-WebRequest -UseBasicParsing -Uri $package.browser_download_url -OutFile $archive
    if ($package.digest -and $package.digest -match "^sha256:([0-9a-fA-F]{64})$") {
        $expected = $Matches[1]
        if ((Get-FileHash -LiteralPath $archive -Algorithm SHA256).Hash -ne $expected) { throw "UST package SHA-256 mismatch." }
    }
    Expand-Archive -Path $archive -DestinationPath $temp -Force
    $binary = Join-Path $temp "ust.exe"
    $sourceConfig = Join-Path $temp "config"
    if (!(Test-Path -LiteralPath $binary -PathType Leaf) -or !(Test-Path -LiteralPath $sourceConfig -PathType Container)) {
        throw "Downloaded package is missing ust.exe or config/."
    }
    $DestinationBinary = [System.IO.Path]::GetFullPath((Join-Path $InstallDir "ust.exe"))
    try {
        $RunningProcesses = Get-CimInstance Win32_Process -ErrorAction Stop | Where-Object {
            $_.ExecutablePath -and [string]::Equals($_.ExecutablePath, $DestinationBinary, [System.StringComparison]::OrdinalIgnoreCase)
        }
    } catch {
        throw "Unable to check whether UST is running; installation was stopped to avoid overwriting an active executable."
    }
    foreach ($ProcessInfo in $RunningProcesses) {
        Write-Host "Stopping running UST process (PID $($ProcessInfo.ProcessId))..."
        Stop-Process -Id $ProcessInfo.ProcessId -Force -ErrorAction Stop
        try { Wait-Process -Id $ProcessInfo.ProcessId -Timeout 15 -ErrorAction SilentlyContinue } catch {}
        if (Get-Process -Id $ProcessInfo.ProcessId -ErrorAction SilentlyContinue) {
            throw "UST process PID $($ProcessInfo.ProcessId) did not stop; installation aborted."
        }
    }
    New-Item -ItemType Directory -Path $InstallDir -Force | Out-Null
    $destinationConfig = Join-Path $InstallDir "config"
    New-Item -ItemType Directory -Path $destinationConfig -Force | Out-Null
    Copy-Item -LiteralPath $binary -Destination (Join-Path $InstallDir "ust.exe") -Force
    Get-ChildItem -LiteralPath $sourceConfig -File -Recurse | ForEach-Object {
        $relativePath = $_.FullName.Substring($sourceConfig.Length).TrimStart([char[]]"\\/")
        $destination = Join-Path $destinationConfig $relativePath
        $destinationDirectory = Split-Path -Parent $destination
        New-Item -ItemType Directory -Path $destinationDirectory -Force | Out-Null
        if (!(Test-Path -LiteralPath $destination)) { Copy-Item -LiteralPath $_.FullName -Destination $destination }
    }
    $runtimeConfig = Join-Path $InstallDir "ust.yaml"
    if (!(Test-Path -LiteralPath $runtimeConfig -PathType Leaf)) {
        Push-Location $InstallDir
        try {
            & (Join-Path $InstallDir "ust.exe") init
            if ($LASTEXITCODE -ne 0) { throw "UST configuration initialization failed." }
        } finally { Pop-Location }
    }
    Write-Host "Installed ust to $InstallDir"
    Write-Host "Configuration file: $runtimeConfig"
    Write-Host "SQLite database default: $(Join-Path $InstallDir 'data/state.db')"
    Write-Host "Run $InstallDir\\ust.exe <command>, or pass --config with an explicit path."
}
finally { Remove-Item $temp -Recurse -Force -ErrorAction SilentlyContinue }
