# ============================================================
# Тест-скрипт экосистемы «Тёплый дом»
# Прогоняет все тест-кейсы и выводит PASS/FAIL
# Включает автоматическую подготовку тестовых данных
# ============================================================

$ErrorActionPreference = "Continue"
$results = @()
$passCount = 0
$failCount = 0

function Test-Case {
    param(
        [string]$ID,
        [string]$Name,
        [scriptblock]$Test
    )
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

# ============================================================
# Подготовка тестовых данных
# ============================================================
Write-Host "`n=== Подготовка тестовых данных ===" -ForegroundColor Yellow

function Prepare-Data {
    Write-Host "Очистка старых данных..." -ForegroundColor Gray

    # Очистка таблиц (в порядке зависимостей)
    docker compose exec -T postgres psql -U smarthome -d smarthome -c "TRUNCATE automation.rule, automation.scenario, telemetry.telemetry_data, control.command, devices.device, devices.device_type, users.house, users.\"user\" RESTART IDENTITY CASCADE;" 2>&1 | Out-Null

    Write-Host "Создание справочника типов устройств..." -ForegroundColor Gray
    docker compose exec -T postgres psql -U smarthome -d smarthome -c "INSERT INTO devices.device_type (code, name) VALUES ('THERMOSTAT','Термостат'),('RELAY','Реле'),('LIGHT','Освещение'),('GATE','Ворота') ON CONFLICT (code) DO NOTHING;" 2>&1 | Out-Null

    Write-Host "Создание пользователя..." -ForegroundColor Gray
    $user = Invoke-Json "POST" "http://localhost:8081/users/register" '{"email":"test@test.com","password":"secret123","full_name":"Иван"}'
    if (-not $user) {
        Write-Host "  WARN: пользователь не создан (возможно, уже существует)" -ForegroundColor Yellow
    } else {
        Write-Host "  Пользователь id=$($user.id)" -ForegroundColor Green
    }

    Write-Host "Создание дома..." -ForegroundColor Gray
    $house = Invoke-Json "POST" "http://localhost:8081/houses" '{"name":"Дом 1","owner_id":1}'
    if (-not $house) {
        Write-Host "  WARN: дом не создан (возможно, уже существует)" -ForegroundColor Yellow
    } else {
        Write-Host "  Дом id=$($house.id)" -ForegroundColor Green
    }

    Write-Host "Создание устройства..." -ForegroundColor Gray
    docker compose exec -T postgres psql -U smarthome -d smarthome -c "INSERT INTO devices.device (house_id, type_id, serial_number) VALUES (1, 1, 'SN-TEST-001') ON CONFLICT (serial_number) DO NOTHING;" 2>&1 | Out-Null
    Write-Host "  Устройство id=1" -ForegroundColor Green

    Write-Host "Создание сценария и правила..." -ForegroundColor Gray
    docker compose exec -T postgres psql -U smarthome -d smarthome -c "INSERT INTO automation.scenario (house_id, name) VALUES (1, 'Тест сценария') ON CONFLICT DO NOTHING;" 2>&1 | Out-Null
    docker compose exec -T postgres psql -U smarthome -d smarthome -c "INSERT INTO automation.rule (scenario_id, device_id, condition, action) VALUES (1, 1, '{\"operator\":\">\",\"threshold\":25}', '{\"action\":\"TURN_ON\"}') ON CONFLICT DO NOTHING;" 2>&1 | Out-Null
    Write-Host "  Правило: температура > 25 → TURN_ON" -ForegroundColor Green

    Write-Host "`nПодготовка завершена." -ForegroundColor Green
}

Prepare-Data

# ============================================================
# Группа 1. Инфраструктура
# ============================================================
Write-Host "`n=== Группа 1. Инфраструктура ===" -ForegroundColor Yellow

Test-Case "TC-01" "PostgreSQL и MQTT запущены" {
    $pg = docker compose ps postgres --format "{{.Status}}" 2>$null
    $mqtt = docker compose ps mqtt --format "{{.Status}}" 2>$null
    return ($pg -match "Up" -and $mqtt -match "Up")
}

Test-Case "TC-02" "Схемы БД созданы" {
    $schemas = docker compose exec -T postgres psql -U smarthome -d smarthome -t -c "SELECT schema_name FROM information_schema.schemata WHERE schema_name IN ('users','devices','control','automation','telemetry','catalog');" 2>$null
    return ($schemas -match "users" -and $schemas -match "devices" -and $schemas -match "control" -and $schemas -match "automation" -and $schemas -match "telemetry" -and $schemas -match "catalog")
}

Test-Case "TC-03" "Health-check всех сервисов" {
    $ports = 8080, 8081, 8082, 8083, 8084, 8085, 8086
    $allOk = $true
    foreach ($p in $ports) {
        $r = Invoke-Json "GET" "http://localhost:$p/health"
        if (-not $r -or $r.status -ne "ok") { $allOk = $false }
    }
    return $allOk
}

# ============================================================
# Группа 2. Identity & User Service
# ============================================================
Write-Host "`n=== Группа 2. Identity & User Service ===" -ForegroundColor Yellow

Test-Case "TC-04" "Регистрация пользователя" {
    $r = Invoke-Json "POST" "http://localhost:8081/users/register" '{"email":"test2@test.com","password":"secret123","full_name":"Пётр"}'
    return ($r -and $r.id -gt 0 -and $r.email -eq "test2@test.com")
}

Test-Case "TC-05" "Дублирующийся email → 409" {
    $code = Get-StatusCode "POST" "http://localhost:8081/users/register" '{"email":"test2@test.com","password":"secret123","full_name":"Пётр"}'
    return ($code -eq 409)
}

Test-Case "TC-06" "Создание дома" {
    $r = Invoke-Json "POST" "http://localhost:8081/houses" '{"name":"Дом 2","owner_id":1}'
    return ($r -and $r.owner_id -eq 1)
}

Test-Case "TC-07" "Получение дома" {
    $r = Invoke-Json "GET" "http://localhost:8081/houses/1"
    return ($r -and $r.id -eq 1)
}

Test-Case "TC-08" "Несуществующий дом → 404" {
    $code = Get-StatusCode "GET" "http://localhost:8081/houses/999"
    return ($code -eq 404)
}

# ============================================================
# Группа 3. Device Service
# ============================================================
Write-Host "`n=== Группа 3. Device Service ===" -ForegroundColor Yellow

Test-Case "TC-09" "Получение устройства" {
    $r = Invoke-Json "GET" "http://localhost:8082/devices/1"
    return ($r -and $r.id -eq 1)
}

Test-Case "TC-10" "Несуществующее устройство → 404" {
    $code = Get-StatusCode "GET" "http://localhost:8082/devices/999"
    return ($code -eq 404)
}

Test-Case "TC-11" "Обновление состояния → ONLINE" {
    $r = Invoke-Json "PATCH" "http://localhost:8082/devices/1/state" '{"status":"ONLINE"}'
    return ($r -and $r.status -eq "ONLINE")
}

Test-Case "TC-12" "Невалидный статус → 400" {
    $code = Get-StatusCode "PATCH" "http://localhost:8082/devices/1/state" '{"status":"BROKEN"}'
    return ($code -eq 400)
}

Test-Case "TC-13" "Отправка команды → SENT" {
    $r = Invoke-Json "POST" "http://localhost:8082/devices/1/commands" '{"action":"TURN_ON"}'
    return ($r -and $r.status -eq "SENT")
}

# ============================================================
# Группа 4. Telemetry Service
# ============================================================
Write-Host "`n=== Группа 4. Telemetry Service ===" -ForegroundColor Yellow

Test-Case "TC-14" "Текущее показание" {
    $r = Invoke-Json "GET" "http://localhost:8085/telemetry/devices/1/current"
    return ($r -and $r.metric -eq "temperature")
}

Test-Case "TC-15" "История показаний" {
    $r = Invoke-Json "GET" "http://localhost:8085/telemetry/devices/1/history"
    return ($r -and $r.Count -gt 0)
}

Test-Case "TC-16" "Нет показаний → 404" {
    $code = Get-StatusCode "GET" "http://localhost:8085/telemetry/devices/999/current"
    return ($code -eq 404)
}

# ============================================================
# Группа 5. MQTT и асинхронное взаимодействие
# ============================================================
Write-Host "`n=== Группа 5. MQTT и асинхронное взаимодействие ===" -ForegroundColor Yellow

Test-Case "TC-17" "Публикация показания в MQTT" {
    $out = docker compose exec -T mqtt mosquitto_pub -t "telemetry/readings" -m '{"device_id":1,"metric":"temperature","value":22.5,"unit":"celsius"}' 2>&1
    return ($LASTEXITCODE -eq 0)
}

Test-Case "TC-18" "Показание записано в БД" {
    Start-Sleep -Seconds 2
    $r = Invoke-Json "GET" "http://localhost:8085/telemetry/devices/1/current"
    return ($r -and $r.value -eq 22.5)
}

Test-Case "TC-19" "Правило срабатывает (> 25)" {
    docker compose exec -T mqtt mosquitto_pub -t "telemetry/readings" -m '{"device_id":1,"metric":"temperature","value":30.0,"unit":"celsius"}' 2>&1 | Out-Null
    Start-Sleep -Seconds 2
    $logs = docker compose logs automation-service --tail 20 2>&1
    return ($logs -match "rule .* triggered")
}

Test-Case "TC-20" "Правило НЕ срабатывает (< 25)" {
    docker compose exec -T mqtt mosquitto_pub -t "telemetry/readings" -m '{"device_id":1,"metric":"temperature","value":20.0,"unit":"celsius"}' 2>&1 | Out-Null
    Start-Sleep -Seconds 2
    $logs = docker compose logs automation-service --tail 5 2>&1
    return ($logs -notmatch "rule .* triggered.*20")
}

Test-Case "TC-21" "Полный цикл автоматизации" {
    docker compose exec -T mqtt mosquitto_pub -t "telemetry/readings" -m '{"device_id":1,"metric":"temperature","value":30.0,"unit":"celsius"}' 2>&1 | Out-Null
    Start-Sleep -Seconds 2
    $logs = docker compose logs automation-service --tail 20 2>&1
    return ($logs -match "published command to devices/1/commands")
}

# ============================================================
# Группа 6. API Gateway
# ============================================================
Write-Host "`n=== Группа 6. API Gateway ===" -ForegroundColor Yellow

Test-Case "TC-22" "Проксирование к Device Service" {
    $r = Invoke-Json "GET" "http://localhost:8080/devices/1"
    return ($r -and $r.id -eq 1)
}

Test-Case "TC-23" "Проксирование к Telemetry Service" {
    $r = Invoke-Json "GET" "http://localhost:8080/telemetry/devices/1/current"
    return ($r -and $r.metric -eq "temperature")
}

Test-Case "TC-24" "Проксирование к Identity Service" {
    $r = Invoke-Json "GET" "http://localhost:8080/houses/1"
    return ($r -and $r.id -eq 1)
}

# ============================================================
# Группа 7. Home Control Service
# ============================================================
Write-Host "`n=== Группа 7. Home Control Service ===" -ForegroundColor Yellow

Test-Case "TC-25" "Команда через Home Control" {
    $r = Invoke-Json "POST" "http://localhost:8083/control/devices/1/commands" '{"action":"TURN_OFF"}'
    return ($r -and $r.status -eq "SENT")
}

# ============================================================
# Итоги
# ============================================================
Write-Host "`n`n============================================" -ForegroundColor Yellow
Write-Host "ИТОГИ ТЕСТИРОВАНИЯ" -ForegroundColor Yellow
Write-Host "============================================" -ForegroundColor Yellow
Write-Host "Пройдено: $passCount" -ForegroundColor Green
Write-Host "Провалено: $failCount" -ForegroundColor Red
Write-Host "Всего: $($passCount + $failCount)" -ForegroundColor White

$results | Format-Table -AutoSize

if ($failCount -gt 0) {
    exit 1
} else {
    exit 0
}
