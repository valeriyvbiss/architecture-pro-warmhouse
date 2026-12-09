# ============================================================
# Полная инициализация экосистемы (адание 5)
# ============================================================

$ErrorActionPreference = "Stop"

Write-Host "`n============================================" -ForegroundColor Yellow
Write-Host "Подготовка (Задание 5)" -ForegroundColor Yellow
Write-Host "============================================" -ForegroundColor Yellow

function Invoke-DockerCompose {
    param([string[]]$Args)
    $output = & docker compose @Args 2>&1
    $output = $output | Where-Object { $_ -notmatch 'version is obsolete' }
    return $output
}

Write-Host "`n[1/5] Очистка данных..." -ForegroundColor Cyan

$pgRunning = (Invoke-DockerCompose @("ps", "postgres", "--format", "{{.Status}}")) -join ""
if ($pgRunning -match "Up") {
    Write-Host "  Очистка таблицы sensors..." -ForegroundColor Gray
    Invoke-DockerCompose @("exec", "-T", "postgres", "psql", "-U", "smarthome", "-d", "smarthome", "-c", "TRUNCATE TABLE sensors RESTART IDENTITY CASCADE;") | Out-Null
    Write-Host "  Таблица sensors очищена" -ForegroundColor Green
} else {
    Write-Host "  Postgres не запущен — пропускаю очистку" -ForegroundColor Yellow
}

Write-Host "`n[2/5] Запуск контейнеров..." -ForegroundColor Cyan
Invoke-DockerCompose @("up", "-d", "postgres", "temperature-api", "app") | Out-Null
Write-Host "  Контейнеры запущены" -ForegroundColor Green

Write-Host "`n[3/5] Ожидание temperature-api..." -ForegroundColor Cyan
$ready = $false
for ($i = 0; $i -lt 30; $i++) {
    try {
        $r = Invoke-RestMethod -Uri "http://localhost:8081/temperature?location=init" -TimeoutSec 2 -ErrorAction Stop
        if ($r) { $ready = $true; break }
    } catch {
        Start-Sleep -Seconds 1
    }
}
if (-not $ready) {
    Write-Host "  Сервис temperature-api не готов" -ForegroundColor Red
    exit 1
}
Write-Host " Сервис temperature-api готов" -ForegroundColor Green

Write-Host "`n[4/5] Ожидание монолита..." -ForegroundColor Cyan
$ready = $false
for ($i = 0; $i -lt 30; $i++) {
    try {
        $r = Invoke-RestMethod -Uri "http://localhost:8080/health" -TimeoutSec 2 -ErrorAction Stop
        if ($r) { $ready = $true; break }
    } catch {
        Start-Sleep -Seconds 1
    }
}
if (-not $ready) {
    Write-Host "  Монолит не готов" -ForegroundColor Red
    exit 1
}
Write-Host "  Монолит готов" -ForegroundColor Green

Write-Host "`n[5/5] Создание тестовых датчиков..." -ForegroundColor Cyan

$sensors = @(
    @{ name = "Living Room Temperature"; type = "temperature"; location = "Living Room"; unit = "°C" },
    @{ name = "Bedroom Temperature";     type = "temperature"; location = "Bedroom";     unit = "°C" },
    @{ name = "Kitchen Temperature";     type = "temperature"; location = "Kitchen";     unit = "°C" },
    @{ name = "Outdoor Temperature";     type = "temperature"; location = "Outdoor";     unit = "°C" }
)

$createdIds = @()
foreach ($s in $sensors) {
    $body = $s | ConvertTo-Json
    try {
        $r = Invoke-RestMethod -Method Post -Uri "http://localhost:8080/api/v1/sensors" -ContentType "application/json" -Body $body -ErrorAction Stop
        $createdIds += $r.id
        Write-Host "  Датчик id=$($r.id): $($s.name)" -ForegroundColor Green
    } catch {
        Write-Host "  $($s.name) — $($_.Exception.Message)" -ForegroundColor Red
    }
}

Write-Host "`n============================================" -ForegroundColor Yellow
Write-Host "Выполнено" -ForegroundColor Green
Write-Host "============================================" -ForegroundColor Yellow
Write-Host "temperature-api: http://localhost:8081" -ForegroundColor White
Write-Host "Монолит:         http://localhost:8080" -ForegroundColor White
Write-Host "Датчиков создано: $($createdIds.Count)" -ForegroundColor White
Write-Host "ID: $($createdIds -join ', ')" -ForegroundColor White

Write-Host "`n Проверка:" -ForegroundColor White
Write-Host "  Invoke-RestMethod 'http://localhost:8080/api/v1/sensors'" -ForegroundColor White
Write-Host "  Invoke-RestMethod 'http://localhost:8081/temperature?location=Moscow'" -ForegroundColor White