param(
    [switch]$SkipDockerDaemon
)

$ErrorActionPreference = 'Stop'

$candidatePaths = @(
    'C:\Program Files\Go\bin',
    (Join-Path $env:USERPROFILE 'go\bin'),
    'C:\Program Files\Docker\Docker\resources\bin',
    (Join-Path $env:LOCALAPPDATA 'Microsoft\WinGet\Links'),
    (Join-Path $env:LOCALAPPDATA 'nvs\default')
)

foreach ($p in $candidatePaths) {
    if ((Test-Path $p) -and ($env:Path -notlike "*$p*")) {
        $env:Path = "$p;$env:Path"
    }
}

$failed = $false

function Assert-ToolVersion {
    param(
        [string]$Name,
        [string]$ArgsStr,
        [version]$MinVersion,
        [string]$RegexPattern
    )

    $cmd = Get-Command $Name -ErrorAction SilentlyContinue
    if (-not $cmd) {
        Write-Host ("MISSING: {0}" -f $Name) -ForegroundColor Red
        $script:failed = $true
        return
    }

    $raw = (& $cmd.Source $ArgsStr 2>&1 | Out-String).Trim()
    if ($LASTEXITCODE -ne 0) {
        Write-Host ("ERROR running {0}: {1}" -f $Name, $raw) -ForegroundColor Red
        $script:failed = $true
        return
    }

    if ($MinVersion -and $RegexPattern) {
        if ($raw -match $RegexPattern) {
            $actual = [version]$Matches[1]
            if ($actual -lt $MinVersion) {
                Write-Host ("OUTDATED: {0} {1} < minimum {2}" -f $Name, $actual, $MinVersion) -ForegroundColor Red
                $script:failed = $true
                return
            }
        }
        else {
            Write-Host ("UNPARSEABLE VERSION for {0}: {1}" -f $Name, $raw) -ForegroundColor Red
            $script:failed = $true
            return
        }
    }

    Write-Host ("OK: {0} -> {1} ({2})" -f $Name, $cmd.Source, ($raw -split "`r?`n" | Select-Object -First 1))
}

Assert-ToolVersion -Name 'go' -ArgsStr 'version' -MinVersion ([version]'1.27.0') -RegexPattern 'go(\d+\.\d+(?:\.\d+)?)'
Assert-ToolVersion -Name 'node' -ArgsStr '--version' -MinVersion ([version]'22.0.0') -RegexPattern 'v(\d+\.\d+\.\d+)'
Assert-ToolVersion -Name 'pnpm' -ArgsStr '--version' -MinVersion ([version]'10.0.0') -RegexPattern '(\d+\.\d+\.\d+)'
Assert-ToolVersion -Name 'sqlc' -ArgsStr 'version' -MinVersion ([version]'1.30.0') -RegexPattern 'v?(\d+\.\d+\.\d+)'
Assert-ToolVersion -Name 'golangci-lint' -ArgsStr 'version' -MinVersion ([version]'2.0.0') -RegexPattern '(\d+\.\d+\.\d+)'
Assert-ToolVersion -Name 'govulncheck' -ArgsStr '-version' -MinVersion $null -RegexPattern $null
Assert-ToolVersion -Name 'docker' -ArgsStr '--version' -MinVersion $null -RegexPattern $null

if (-not $SkipDockerDaemon) {
    $dockerCmd = Get-Command 'docker' -ErrorAction SilentlyContinue
    if ($dockerCmd) {
        $daemonOut = (& $dockerCmd.Source info --format '{{.ServerVersion}}' 2>&1 | Out-String).Trim()
        if ($LASTEXITCODE -ne 0 -or [string]::IsNullOrWhiteSpace($daemonOut)) {
            Write-Host ("DOCKER DAEMON OFFLINE: {0}" -f $daemonOut) -ForegroundColor Yellow
            $failed = $true
        }
        else {
            Write-Host ("OK: Docker daemon active (Server {0})" -f $daemonOut)
        }
    }
}

if ($failed) {
    exit 1
}

Write-Host "ALL CHECKED TOOLCHAIN REQUIREMENTS SATISFIED."
exit 0
