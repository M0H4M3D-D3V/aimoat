# AIMoat launcher for Windows PowerShell 5.1 and PowerShell 7.
# Downloads the generator for this computer from the latest release, checks its
# SHA-256 checksum, runs it in the current folder, and removes the download.
#
#   irm https://raw.githubusercontent.com/M0H4M3D-D3V/aimoat/main/run.ps1 | iex
#   & ([scriptblock]::Create((irm https://raw.githubusercontent.com/M0H4M3D-D3V/aimoat/main/run.ps1))) --offline
#
# Everything runs inside this script block, so it never closes or changes your session.
& {
    $ErrorActionPreference = 'Stop'
    $repo = if ($env:AIMOAT_REPO) { $env:AIMOAT_REPO } else { 'M0H4M3D-D3V/aimoat' }
    $base = if ($env:AIMOAT_BASE) { $env:AIMOAT_BASE } else { "https://github.com/$repo/releases/latest/download" }

    $os = 'windows'; $ext = '.exe'
    if ($IsLinux) { $os = 'linux'; $ext = '' } elseif ($IsMacOS) { $os = 'darwin'; $ext = '' }
    # Windows always sets PROCESSOR_ARCHITECTURE (PROCESSOR_ARCHITEW6432 in a 32-bit
    # PowerShell on 64-bit Windows). PowerShell 7 on Linux or macOS uses the fallbacks.
    $cpu = $env:PROCESSOR_ARCHITEW6432
    if (-not $cpu) { $cpu = $env:PROCESSOR_ARCHITECTURE }
    if (-not $cpu) { try { $cpu = [string][Runtime.InteropServices.RuntimeInformation]::OSArchitecture } catch { } }
    if (-not $cpu -and (Get-Command uname -ErrorAction SilentlyContinue)) { $cpu = (& uname -m) }
    $arch = switch -Regex ([string]$cpu) {
        '^(?i)(amd64|x64|x86_64)$' { 'amd64' }
        '^(?i)(arm64|aarch64)$' { 'arm64' }
        default { '' }
    }
    if (-not $arch) {
        Write-Host "AIMoat: unsupported CPU '$cpu' (needs 64-bit x86 or ARM)" -ForegroundColor Red
        return
    }
    $name = "aimoat_${os}_${arch}${ext}"
    $tmp = Join-Path ([IO.Path]::GetTempPath()) ("aimoat-" + [guid]::NewGuid().ToString('N'))
    New-Item -ItemType Directory -Path $tmp | Out-Null
    $oldProtocol = [Net.ServicePointManager]::SecurityProtocol
    try {
        [Net.ServicePointManager]::SecurityProtocol = $oldProtocol -bor [Net.SecurityProtocolType]::Tls12
        $exe = Join-Path $tmp ('aimoat' + $ext)
        $sums = Join-Path $tmp 'SHA256SUMS'
        Invoke-WebRequest -Uri "$base/$name" -OutFile $exe -UseBasicParsing
        Invoke-WebRequest -Uri "$base/SHA256SUMS" -OutFile $sums -UseBasicParsing
        $line = Get-Content $sums | Where-Object { $_ -match "^([0-9a-f]{64}) [ *]?$([regex]::Escape($name))$" } | Select-Object -First 1
        if (-not $line) { throw "no checksum listed for $name" }
        $expected = ($line -split ' ')[0]
        $actual = (Get-FileHash -Algorithm SHA256 -LiteralPath $exe).Hash.ToLower()
        if ($expected -ne $actual) { throw "checksum mismatch for ${name}: refusing to run it" }
        if ($ext -eq '') { & chmod +x $exe }
        & $exe @args
    } catch {
        Write-Host "AIMoat: $($_.Exception.Message)" -ForegroundColor Red
    } finally {
        [Net.ServicePointManager]::SecurityProtocol = $oldProtocol
        Remove-Item -LiteralPath $tmp -Recurse -Force -ErrorAction SilentlyContinue
    }
} @args
