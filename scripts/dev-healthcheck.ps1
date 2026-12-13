$ErrorActionPreference = 'Stop'

$failed = $false

function Test-HttpEndpoint {
    param(
        [string]$Name,
        [string]$Url,
        [int[]]$OkStatusCodes = @(200)
    )
    try {
        $resp = Invoke-WebRequest -Uri $Url -Method Get -TimeoutSec 4 -UseBasicParsing
        if ($OkStatusCodes -contains [int]$resp.StatusCode) {
            Write-Host ("OK: {0} -> HTTP {1} ({2})" -f $Name, $resp.StatusCode, $Url)
            return $resp.Content
        }
        Write-Host ("FAIL: {0} -> HTTP {1}" -f $Name, $resp.StatusCode) -ForegroundColor Red
        $script:failed = $true
        return $null
    }
    catch {
        $code = $null
        if ($_.Exception.Response) {
            $code = [int]$_.Exception.Response.StatusCode
        }
        if ($code -and ($OkStatusCodes -contains $code)) {
            Write-Host ("OK: {0} -> HTTP {1} ({2})" -f $Name, $code, $Url)
            return ''
        }
        Write-Host ("FAIL: {0} ({1}) -> {2}" -f $Name, $Url, $_.Exception.Message) -ForegroundColor Red
        $script:failed = $true
        return $null
    }
}

function Test-TcpPort {
    param([string]$Name, [string]$HostName, [int]$Port)
    $client = New-Object System.Net.Sockets.TcpClient
    try {
        $iar = $client.BeginConnect($HostName, $Port, $null, $null)
        if (-not $iar.AsyncWaitHandle.WaitOne(2000, $false)) {
            throw "TCP connect timeout"
        }
        $client.EndConnect($iar)
        Write-Host ("OK: {0} -> TCP {1}:{2} reachable" -f $Name, $HostName, $Port)
    }
    catch {
        Write-Host ("FAIL: {0} ({1}:{2}) -> {3}" -f $Name, $HostName, $Port, $_.Exception.Message) -ForegroundColor Red
        $script:failed = $true
    }
    finally {
        $client.Close()
    }
}

Test-TcpPort -Name 'PostgreSQL 18' -HostName '127.0.0.1' -Port 5432
$valkeyPort = if ($env:DEV_VALKEY_PORT) { [int]$env:DEV_VALKEY_PORT } else { 16379 }
Test-TcpPort -Name 'Valkey' -HostName '127.0.0.1' -Port $valkeyPort

$natsVarz = Test-HttpEndpoint -Name 'NATS JetStream' -Url 'http://127.0.0.1:8222/varz'
if ($natsVarz) {
    $natsObj = $natsVarz | ConvertFrom-Json
    if ($natsObj.jetstream) {
        Write-Host "OK: NATS JetStream enabled"
    } else {
        Write-Host "FAIL: NATS running without JetStream (-js)" -ForegroundColor Red
        $failed = $true
    }
}

Test-HttpEndpoint -Name 'Typesense' -Url 'http://127.0.0.1:8108/health' | Out-Null
Test-HttpEndpoint -Name 'OpenBao Dev' -Url 'http://127.0.0.1:8200/v1/sys/health' -OkStatusCodes @(200, 429) | Out-Null
Test-HttpEndpoint -Name 'Keycloak Dev' -Url 'http://127.0.0.1:8080/realms/master/.well-known/openid-configuration' | Out-Null

$fliptJson = Test-HttpEndpoint -Name 'Flipt Flags' -Url 'http://127.0.0.1:8081/api/v1/namespaces/default/flags'
if ($fliptJson) {
    $fliptObj = $fliptJson | ConvertFrom-Json
    $modFlags = @($fliptObj.flags | Where-Object { $_.key -like 'mod_*' })
    $enabledMods = @($modFlags | Where-Object { $_.enabled -eq $true })
    Write-Host ("Flipt mod_* count={0}, enabled={1}" -f $modFlags.Count, $enabledMods.Count)
    if ($modFlags.Count -ne 29 -or $enabledMods.Count -ne 0) {
        Write-Host "FAIL: Expected exact 29 mod_* flags all with enabled=false" -ForegroundColor Red
        $failed = $true
    }
}

$dockerCmd = Get-Command 'docker' -ErrorAction SilentlyContinue
if ($dockerCmd) {
    $prevPref = $ErrorActionPreference
    $ErrorActionPreference = 'Continue'
    try {
        $pgOut = (& $dockerCmd.Source exec simrs-dev-postgres psql -U postgres -d simrs_dev -tAc "SELECT uuidv7()::text || '|' || (SELECT count(*) FROM pg_extension WHERE extname IN ('timescaledb','vector'));" 2>&1 | Out-String).Trim()
        if ($LASTEXITCODE -eq 0 -and $pgOut -match '\|2$') {
            Write-Host ("OK: PG 18 uuidv7() + timescaledb + vector verified ({0})" -f $pgOut)
        } else {
            Write-Host ("FAIL: PG 18 check failed -> {0}" -f $pgOut) -ForegroundColor Red
            $failed = $true
        }
    }
    finally {
        $ErrorActionPreference = $prevPref
    }
}

if ($failed) {
    exit 1
}

Write-Host "DEV SANDBOX HEALTHCHECK PASSED."
exit 0
