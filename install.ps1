# Installs the latest dibs release into %LOCALAPPDATA%\dibs (override with DIBS_DIR).
$ErrorActionPreference = 'Stop'

$arch = if ($env:PROCESSOR_ARCHITECTURE -eq 'ARM64') { 'arm64' } else { 'amd64' }
$asset = "dibs_windows_$arch.exe"
$base = 'https://github.com/KilloconQ/dibs/releases/latest/download'
$dir = if ($env:DIBS_DIR) { $env:DIBS_DIR } else { Join-Path $env:LOCALAPPDATA 'dibs' }
$tmp = Join-Path ([IO.Path]::GetTempPath()) ([guid]::NewGuid())
New-Item -ItemType Directory -Path $tmp | Out-Null

try {
    Invoke-WebRequest "$base/$asset" -OutFile "$tmp\$asset" -UseBasicParsing
    Invoke-WebRequest "$base/checksums.txt" -OutFile "$tmp\checksums.txt" -UseBasicParsing
    $line = Get-Content "$tmp\checksums.txt" | Where-Object { ($_ -split '\s+')[1] -eq $asset }
    $want = ($line -split '\s+')[0]
    if (-not $want -or (Get-FileHash "$tmp\$asset" -Algorithm SHA256).Hash -ne $want) {
        throw 'checksum mismatch: nothing installed'
    }
    New-Item -ItemType Directory -Path $dir -Force | Out-Null
    Move-Item "$tmp\$asset" (Join-Path $dir 'dibs.exe') -Force
}
finally {
    Remove-Item $tmp -Recurse -Force -ErrorAction SilentlyContinue
}

# Read the raw value: expanding it would freeze entries such as %JAVA_HOME%\bin.
$key = [Microsoft.Win32.Registry]::CurrentUser.OpenSubKey('Environment', $true)
$userPath = [string]$key.GetValue('Path', '', 'DoNotExpandEnvironmentNames')
if (($userPath -split ';') -notcontains $dir) {
    $newPath = (@($userPath.TrimEnd(';'), $dir) | Where-Object { $_ }) -join ';'
    $key.SetValue('Path', $newPath, 'ExpandString')
    Write-Host "added $dir to your PATH; sign out and in, or restart your terminal app"
}
$key.Close()
Write-Host "installed dibs in $dir"
