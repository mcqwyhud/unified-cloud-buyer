param(
    [string]$Version = "latest",
    [string]$InstallDir = "$env:LOCALAPPDATA\Programs\UnifiedCloudBuyer"
)

$ErrorActionPreference = "Stop"
$arch = if ([System.Runtime.InteropServices.RuntimeInformation]::OSArchitecture -eq "Arm64") { "arm64" } else { "amd64" }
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
    New-Item -ItemType Directory -Path $InstallDir -Force | Out-Null
    New-Item -ItemType Directory -Path (Join-Path $InstallDir "config") -Force | Out-Null
    Copy-Item (Join-Path $temp "buyer.exe") (Join-Path $InstallDir "buyer.exe") -Force
    Copy-Item (Join-Path $temp "config\*") (Join-Path $InstallDir "config") -Recurse -Force

    [Environment]::SetEnvironmentVariable("BUYER_CONFIG_DIR", (Join-Path $InstallDir "config"), "User")
    $userPath = [Environment]::GetEnvironmentVariable("Path", "User")
    if (($userPath -split ";") -notcontains $InstallDir) {
        [Environment]::SetEnvironmentVariable("Path", (($userPath.TrimEnd(";") + ";" + $InstallDir).Trim(";")), "User")
    }
    Write-Host "Installed buyer to $InstallDir"
    Write-Host "Open a new terminal to use: buyer version"
}
finally {
    Remove-Item $temp -Recurse -Force -ErrorAction SilentlyContinue
}
