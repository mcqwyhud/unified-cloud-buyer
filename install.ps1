param(
    [string]$Version = "latest",
    [string]$InstallDir = "$env:LOCALAPPDATA\Programs\UnifiedCloudBuyer"
)

$ErrorActionPreference = "Stop"
$architecture = [System.Runtime.InteropServices.RuntimeInformation]::OSArchitecture.ToString()
switch ($architecture) {
    "Arm64" { $arch = "arm64" }
    "X64"   { $arch = "amd64" }
    default { throw "Unsupported Windows architecture: $architecture" }
}

$asset = "unified-cloud-buyer_windows_$arch.zip"
$repo = "mcqwyhud/unified-cloud-buyer"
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

    $binary = Join-Path $temp "buyer.exe"
    $sourceConfig = Join-Path $temp "config"
    if (!(Test-Path -LiteralPath $binary -PathType Leaf) -or
        !(Test-Path -LiteralPath $sourceConfig -PathType Container)) {
        throw "Downloaded package is missing buyer.exe or config/."
    }

    $destinationConfig = Join-Path $InstallDir "config"
    New-Item -ItemType Directory -Path $destinationConfig -Force | Out-Null
    Copy-Item -LiteralPath $binary -Destination (Join-Path $InstallDir "buyer.exe") -Force

    # Copy only missing files. Existing provider settings and credentials are
    # user data and must survive upgrades unchanged.
    Get-ChildItem -LiteralPath $sourceConfig -File -Recurse | ForEach-Object {
        $relativePath = $_.FullName.Substring($sourceConfig.Length).TrimStart([char[]]"\/")
        $destination = Join-Path $destinationConfig $relativePath
        $destinationDirectory = Split-Path -Parent $destination
        New-Item -ItemType Directory -Path $destinationDirectory -Force | Out-Null
        if (!(Test-Path -LiteralPath $destination)) {
            Copy-Item -LiteralPath $_.FullName -Destination $destination
        }
    }

    [Environment]::SetEnvironmentVariable("BUYER_CONFIG_DIR", $destinationConfig, "User")
    $userPath = [Environment]::GetEnvironmentVariable("Path", "User")
    $pathEntries = @($userPath -split ";" | Where-Object { $_ })
    if ($pathEntries -notcontains $InstallDir) {
        $newPath = (@($pathEntries) + $InstallDir) -join ";"
        [Environment]::SetEnvironmentVariable("Path", $newPath, "User")
    }

    Write-Host "Installed buyer to $InstallDir"
    Write-Host "Configuration directory: $destinationConfig"
    Write-Host "Open a new terminal to use: buyer version"
}
finally {
    Remove-Item $temp -Recurse -Force -ErrorAction SilentlyContinue
}
