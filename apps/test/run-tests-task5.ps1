$ErrorActionPreference = "Continue"
$results = @()
$passCount = 0
$failCount = 0
$sensorId = $null

function Test-Case {
    param([string]$ID, [string]$Name, [scriptblock]$Test)
    Write-Host "`n[$ID] $Name" -ForegroundColor Cyan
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

function Get-StatusCode {
    param([string]$Method, [string]$Uri, [string]$Body)
    try {
        if ($Body) {
            Invoke-WebRequest -Method $Method -Uri $Uri -ContentType "application/json" -Body $Body -ErrorAction Stop | Out-Null
        } else {
            Invoke-WebRequest -Method $Method -Uri $Uri -ErrorAction Stop | Out-Null
        }
        return 200
    } catch {
        return [int]$_.Exception.Response.StatusCode
    }
}

Write-Host "`n=== Group 1. Infrastructure ===" -ForegroundColor Yellow

Test-Case "TC-A01" "temperature-api running" {
    $s = docker compose ps temperature-api --format "{{.Status}}" 2>$null
    return ($s -match "Up")
}

Test-Case "TC-A02" "Postgres running with init.sql" {
    $s = docker compose ps postgres --format "{{.Status}}" 2>$null
    $tables = docker compose exec -T postgres psql -U smarthome -d smarthome -t -c "SELECT table_name FROM information_schema.tables WHERE table_name='sensors';" 2>$null
    return ($s -match "Up" -and $tables -match "sensors")
}

Test-Case "TC-A03" "Monolith smart_home running" {
    $s = docker compose ps app --format "{{.Status}}" 2>$null
    return ($s -match "Up")
}

Write-Host "`n=== Group 2. temperature-api ===" -ForegroundColor Yellow

Test-Case "TC-A04" "Get temperature with location" {
    $r = Invoke-Json "GET" "http://localhost:8081/temperature?location=Moscow"
    return ($r -and $r.value -ne $null -and $r.location -eq "Moscow")
}

Test-Case "TC-A05" "Random values" {
    $values = @()
    for ($i=0; $i -lt 5; $i++) {
        $r = Invoke-Json "GET" "http://localhost:8081/temperature?location=Moscow"
        if ($r) { $values += $r.value }
    }
    return ($values | Select-Object -Unique).Count -ge 2
}

Test-Case "TC-A06" "Request without location" {
    $r = Invoke-Json "GET" "http://localhost:8081/temperature"
    return ($r -and $r.location -eq "Unknown" -and $r.sensor_id -eq "0")
}

Test-Case "TC-A07" "Value range 18-25" {
    $allInRange = $true
    for ($i=0; $i -lt 10; $i++) {
        $r = Invoke-Json "GET" "http://localhost:8081/temperature?location=Test"
        if ($r -and ($r.value -lt 18 -or $r.value -gt 25)) { $allInRange = $false }
    }
    return $allInRange
}

Test-Case "TC-A26" "10 calls give different temperatures" {
    $CountTest = 10
    $values = @()
    for ($i=0; $i -lt $CountTest; $i++) {
        $r = Invoke-Json "GET" "http://localhost:8081/temperature?location=Moscow"
        if ($r) { $values += $r.value }
    }
    Write-Host "  CountTest = $CountTest" -ForegroundColor Gray
    Write-Host "  Values: $($values -join ', ')" -ForegroundColor Gray
    $unique = ($values | Select-Object -Unique).Count
    Write-Host "  Unique values: $unique" -ForegroundColor Gray
    return ($values.Count -eq $CountTest -and $unique -ge 2)
}

Test-Case "TC-A18" "Location to sensorId mapping (Living Room)" {
    $r = Invoke-Json "GET" "http://localhost:8081/temperature?location=Living%20Room"
    return ($r -and $r.sensor_id -eq "1" -and $r.location -eq "Living Room")
}

Test-Case "TC-A19" "Location to sensorId mapping (Bedroom)" {
    $r = Invoke-Json "GET" "http://localhost:8081/temperature?location=Bedroom"
    return ($r -and $r.sensor_id -eq "2" -and $r.location -eq "Bedroom")
}

Test-Case "TC-A20" "Location to sensorId mapping (Kitchen)" {
    $r = Invoke-Json "GET" "http://localhost:8081/temperature?location=Kitchen"
    return ($r -and $r.sensor_id -eq "3" -and $r.location -eq "Kitchen")
}

Test-Case "TC-A21" "sensorId to location mapping (1)" {
    $r = Invoke-Json "GET" "http://localhost:8081/temperature?sensorId=1"
    return ($r -and $r.location -eq "Living Room" -and $r.sensor_id -eq "1")
}

Test-Case "TC-A22" "sensorId to location mapping (2)" {
    $r = Invoke-Json "GET" "http://localhost:8081/temperature?sensorId=2"
    return ($r -and $r.location -eq "Bedroom" -and $r.sensor_id -eq "2")
}

Test-Case "TC-A23" "sensorId to location mapping (3)" {
    $r = Invoke-Json "GET" "http://localhost:8081/temperature?sensorId=3"
    return ($r -and $r.location -eq "Kitchen" -and $r.sensor_id -eq "3")
}

Test-Case "TC-A24" "Unknown location gives sensorId 0" {
    $r = Invoke-Json "GET" "http://localhost:8081/temperature?location=Garage"
    return ($r -and $r.sensor_id -eq "0" -and $r.location -eq "Garage")
}

Test-Case "TC-A25" "Path /temperature/{id} maps to location" {
    $r = Invoke-Json "GET" "http://localhost:8081/temperature/1"
    return ($r -and $r.location -eq "Living Room" -and $r.sensor_id -eq "1")
}

Write-Host "`n=== Group 3. Monolith smart_home ===" -ForegroundColor Yellow

Test-Case "TC-A08" "Create Sensor" {
    $body = '{"name":"Living Room Temperature","type":"temperature","location":"Living Room","unit":"°C"}'
    $r = Invoke-Json "POST" "http://localhost:8080/api/v1/sensors" $body
    if ($r -and $r.id -gt 0) {
        $script:sensorId = $r.id
        return $true
    }
    return $false
}

Test-Case "TC-A09" "Get All Sensors" {
    $r = Invoke-Json "GET" "http://localhost:8080/api/v1/sensors"
    return ($r -and $r.Count -gt 0)
}

Test-Case "TC-A10" "Different temperature on Get All Sensors" {
    $temps = @()
    for ($i=0; $i -lt 3; $i++) {
        $r = Invoke-Json "GET" "http://localhost:8080/api/v1/sensors"
        if ($r -and $r[0].value) { $temps += $r[0].value }
    }
    return ($temps | Select-Object -Unique).Count -ge 2
}

Test-Case "TC-A11" "Get Sensor by ID" {
    $r = Invoke-Json "GET" "http://localhost:8080/api/v1/sensors/$script:sensorId"
    return ($r -and $r.id -eq $script:sensorId)
}

Test-Case "TC-A12" "404 for non-existent sensor" {
    $code = Get-StatusCode "GET" "http://localhost:8080/api/v1/sensors/99999"
    return ($code -eq 404)
}

Test-Case "TC-A13" "Update Sensor" {
    $body = '{"name":"Sensor Updated","type":"temperature","location":"SPb","unit":"°C"}'
    $r = Invoke-Json "PUT" "http://localhost:8080/api/v1/sensors/$script:sensorId" $body
    return ($r -and $r.name -eq "Sensor Updated")
}

Test-Case "TC-A15" "Update Sensor Value (PATCH)" {
    $body = '{"value":25.5,"status":"active"}'
    $r = Invoke-Json "PATCH" "http://localhost:8080/api/v1/sensors/$script:sensorId/value" $body
    return ($r -and $r.message -eq "Sensor value updated successfully")
}

Test-Case "TC-A14" "Delete Sensor" {
    $code = Get-StatusCode "DELETE" "http://localhost:8080/api/v1/sensors/$script:sensorId"
    return ($code -eq 200 -or $code -eq 204)
}

Write-Host "`n=== Group 4. Integration ===" -ForegroundColor Yellow

Test-Case "TC-A16" "Monolith gets temperature from temperature-api" {
    $r = Invoke-Json "GET" "http://localhost:8080/api/v1/sensors"
    return ($r -ne $null)
}

Test-Case "TC-A17" "Monolith does not crash when temperature-api down" {
    docker compose stop temperature-api 2>&1 | Out-Null
    Start-Sleep -Seconds 2
    $r = Invoke-Json "GET" "http://localhost:8080/api/v1/sensors"
    docker compose start temperature-api 2>&1 | Out-Null
    return ($r -ne $null)
}

Write-Host "`n`n============================================" -ForegroundColor Yellow
Write-Host "TEST RESULTS (Task 5)" -ForegroundColor Yellow
Write-Host "============================================" -ForegroundColor Yellow
Write-Host "Passed: $passCount" -ForegroundColor Green
Write-Host "Failed: $failCount" -ForegroundColor Red
Write-Host "Total: $($passCount + $failCount)" -ForegroundColor White

$results | Format-Table -AutoSize

if ($failCount -gt 0) { exit 1 } else { exit 0 }