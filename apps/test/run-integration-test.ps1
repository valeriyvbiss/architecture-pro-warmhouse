$ErrorActionPreference = "Continue"
$results = @()
$passCount = 0
$failCount = 0

function Test-Case {
    param([string]$ID, [string]$Name, [scriptblock]$Test)
    Write-Host "
[$ID] $Name" -ForegroundColor Cyan
    try {
        $result = & $Test
        if ($result) {
            Write-Host "  PASS" -ForegroundColor Green
            $script:passCount++
            $script:results += [PSCustomObject]@{ ID=$ID; Name=$Name; Status="PASS" }
        } else {
            Write-Host "  FAIL" -ForegroundColor Red
            $script:failCount++
            $script:results += [PSCustomObject]@{ ID=$ID; Name=$Name; Status="FAIL" }
        }
    } catch {
        Write-Host "  FAIL: $($_.Exception.Message)" -ForegroundColor Red
        $script:failCount++
        $script:results += [PSCustomObject]@{ ID=$ID; Name=$Name; Status="FAIL" }
    }
}

function Invoke-Json {
    param([string]$Method, [string]$Uri, [string]$Body)
    try {
        if ($Body) {
            return Invoke-RestMethod -Method $Method -Uri $Uri -ContentType "application/json" -Body $Body -ErrorAction Stop
        } else {
            return Invoke-RestMethod -Method $Method -Uri $Uri -ErrorAction Stop
        }
    } catch {
        return $null
    }
}

Write-Host "
============================================" -ForegroundColor Yellow
Write-Host "INTEGRATION TEST (Task 6)" -ForegroundColor Yellow
Write-Host "Monolith -> MQTT -> Microservices" -ForegroundColor Yellow
Write-Host "============================================" -ForegroundColor Yellow

Write-Host "
=== Group 1. Infrastructure ===" -ForegroundColor Yellow

Test-Case "IT-01" "Monolith running" {
    $s = docker compose ps app --format "{{.Status}}" 2>$null
    return ($s -match "Up")
}

Test-Case "IT-02" "MQTT broker running" {
    $s = docker ps --format "{{.Names}} {{.Status}}" 2>$null | Select-String "warmhouse-mqtt"
    return ($s -match "Up")
}

Test-Case "IT-03" "Telemetry-service running" {
    $s = docker ps --format "{{.Names}} {{.Status}}" 2>$null | Select-String "warmhouse-telemetry"
    return ($s -match "Up")
}

Test-Case "IT-04" "Monolith in warmhouse-network" {
    $net = docker inspect smarthome-app --format "{{json .NetworkSettings.Networks}}" 2>$null
    return ($net -match "warmhouse-network")
}

Test-Case "IT-05" "Telemetry in warmhouse-network" {
    $net = docker inspect warmhouse-telemetry --format "{{json .NetworkSettings.Networks}}" 2>$null
    return ($net -match "warmhouse-network")
}

Write-Host "
=== Group 2. MQTT Connection ===" -ForegroundColor Yellow

Test-Case "IT-06" "Monolith connected to MQTT" {
    $logs = docker compose logs app 2>&1
    return ($logs -match "Connected to MQTT broker")
}

Test-Case "IT-07" "Telemetry subscribed to telemetry/readings" {
    $logs = docker logs warmhouse-telemetry 2>&1
    return ($logs -match "subscribed to telemetry/readings")
}

Test-Case "IT-08" "MQTT_BROKER_URL points to warmhouse-mqtt" {
    $url = docker compose exec -T app printenv MQTT_BROKER_URL 2>$null
    return ($url -match "warmhouse-mqtt")
}

Write-Host "
=== Group 3. Publish and Receive ===" -ForegroundColor Yellow

Test-Case "IT-09" "Create sensor in monolith" {
    $body = '{"name":"Integration Test Sensor","type":"temperature","location":"Living Room","unit":"C"}'
    $r = Invoke-Json "POST" "http://localhost:8080/api/v1/sensors" $body
    return ($r -and $r.id -gt 0)
}

Test-Case "IT-10" "Monolith publishes to MQTT" {
    Invoke-Json "GET" "http://localhost:8080/api/v1/sensors" | Out-Null
    Start-Sleep -Seconds 2
    $logs = docker compose logs app --tail 50 2>&1
    return ($logs -match "published reading to telemetry/readings")
}

Test-Case "IT-11" "Telemetry no insert errors" {
    $logs = docker logs warmhouse-telemetry --tail 100 2>&1
    $hasError = ($logs -match "insert reading error")
    return (-not $hasError)
}

Test-Case "IT-12" "Data saved in shared DB" {
    $data = docker compose exec -T postgres psql -U smarthome -d smarthome -t -A -c "SELECT COUNT(*) FROM telemetry.telemetry_data;" 2>$null
    $countStr = ($data | Out-String).Trim()
    Write-Host "  Count: $countStr" -ForegroundColor Gray
    $count = 0
    if ([int]::TryParse($countStr, [ref]$count)) {
        return ($count -gt 0)
    }
    return $false
}

Write-Host "

============================================" -ForegroundColor Yellow
Write-Host "RESULTS" -ForegroundColor Yellow
Write-Host "============================================" -ForegroundColor Yellow
Write-Host "Passed: $passCount" -ForegroundColor Green
Write-Host "Failed: $failCount" -ForegroundColor Red
Write-Host "Total: $($passCount + $failCount)" -ForegroundColor White

$results | Format-Table -AutoSize

if ($failCount -gt 0) { exit 1 } else { exit 0 }