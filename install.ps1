param(
    [string]$Version = "latest",
    [string]$InstallDir = (Get-Location).Path
)

$ErrorActionPreference = "Stop"
$architecture = [System.Runtime.InteropServices.RuntimeInformation]::OSArchitecture.ToString()
switch ($architecture) {
    "Arm64" { $arch = "arm64" }
    "X64"   { $arch = "amd64" }
    default { throw "Unsupported Windows architecture: $architecture" }
}

$asset = "unified-service-tool_windows_$arch.zip"
$repo = "mcqwyhud/unified-service-tool"
if ($Version -eq "latest") {
    $url = "https://github.com/$repo/releases/latest/download/$asset"
} else {
    $url = "https://github.com/$repo/releases/download/$Version/$asset"
}

$temp = Join-Path ([System.IO.Path]::GetTempPath()) ([guid]::NewGuid().ToString())
New-Item -ItemType Directory -Path $temp | Out-Null
try {
    $archive = Join-Path $temp $asset
    Invoke-WebRequest -Uri $url -OutFile $archive
    Expand-Archive -Path $archive -DestinationPath $temp -Force

    $binary = Join-Path $temp "ust.exe"
    $sourceConfig = Join-Path $temp "config"
    if (!(Test-Path -LiteralPath $binary -PathType Leaf) -or
        !(Test-Path -LiteralPath $sourceConfig -PathType Container)) {
        throw "Downloaded package is missing ust.exe or config/."
    }

    New-Item -ItemType Directory -Path $InstallDir -Force | Out-Null
    $destinationConfig = Join-Path $InstallDir "config"
    New-Item -ItemType Directory -Path $destinationConfig -Force | Out-Null
    Copy-Item -LiteralPath $binary -Destination (Join-Path $InstallDir "ust.exe") -Force
    Get-ChildItem -LiteralPath $sourceConfig -File -Recurse | ForEach-Object {
        $relativePath = $_.FullName.Substring($sourceConfig.Length).TrimStart([char[]]"\/")
        $destination = Join-Path $destinationConfig $relativePath
        $destinationDirectory = Split-Path -Parent $destination
        New-Item -ItemType Directory -Path $destinationDirectory -Force | Out-Null
        if (!(Test-Path -LiteralPath $destination)) { Copy-Item -LiteralPath $_.FullName -Destination $destination }
    }

    $runtimeConfig = Join-Path $InstallDir "ust.yaml"
    if (!(Test-Path -LiteralPath $runtimeConfig -PathType Leaf)) {
        $packagedConfig = Join-Path $temp "ust.yaml"
        if (Test-Path -LiteralPath $packagedConfig -PathType Leaf) {
            Copy-Item -LiteralPath $packagedConfig -Destination $runtimeConfig
        } else {
            @"
schema_version: 1
paths:
  provider_config_dir: config
  database: state/ust.db
"@ | Set-Content -LiteralPath $runtimeConfig -Encoding UTF8
        }
    }

    Write-Host "Installed ust to $InstallDir"
    Write-Host "Configuration file: $runtimeConfig"
    Write-Host "Run commands from $InstallDir, or pass --config with an explicit path."
}
finally {
    Remove-Item $temp -Recurse -Force -ErrorAction SilentlyContinue
}
