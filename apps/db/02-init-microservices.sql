-- ============================================================
-- Экосистема «Тёплый дом» — полный скрипт создания объектов БД
-- Общая СУБД PostgreSQL, схемы по микросервисам
-- ============================================================

BEGIN;

-- ============================================================
-- Схема users (Identity & User Service)
-- ============================================================
CREATE SCHEMA IF NOT EXISTS users;

CREATE TABLE users."user" (
    id            BIGSERIAL PRIMARY KEY,
    email         VARCHAR(255) NOT NULL UNIQUE,
    password_hash VARCHAR(255) NOT NULL,
    full_name     VARCHAR(255),
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE users.house (
    id         BIGSERIAL PRIMARY KEY,
    name       VARCHAR(255) NOT NULL,
    address    TEXT,
    owner_id   BIGINT NOT NULL REFERENCES users."user"(id) ON DELETE RESTRICT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_house_owner ON users.house(owner_id);

-- ============================================================
-- Схема devices (Device Service)
-- ============================================================
CREATE SCHEMA IF NOT EXISTS devices;

CREATE TABLE devices.device_type (
    id   BIGSERIAL PRIMARY KEY,
    code VARCHAR(50)  NOT NULL UNIQUE,
    name VARCHAR(255) NOT NULL
);

CREATE TABLE devices.device (
    id            BIGSERIAL PRIMARY KEY,
    house_id      BIGINT NOT NULL REFERENCES users.house(id) ON DELETE CASCADE,
    type_id       BIGINT NOT NULL REFERENCES devices.device_type(id) ON DELETE RESTRICT,
    serial_number VARCHAR(255) NOT NULL UNIQUE,
    status        VARCHAR(50) NOT NULL DEFAULT 'OFFLINE',
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_device_house ON devices.device(house_id);
CREATE INDEX idx_device_type ON devices.device(type_id);

-- ============================================================
-- Схема control (Home Control Service)
-- ============================================================
CREATE SCHEMA IF NOT EXISTS control;

CREATE TABLE control.command (
    id         BIGSERIAL PRIMARY KEY,
    device_id  BIGINT NOT NULL REFERENCES devices.device(id) ON DELETE CASCADE,
    action     VARCHAR(50) NOT NULL,
    payload    JSONB,
    status     VARCHAR(50) NOT NULL DEFAULT 'PENDING',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_command_device ON control.command(device_id);
CREATE INDEX idx_command_status ON control.command(status);

-- ============================================================
-- Схема automation (Automation Service)
-- ============================================================
CREATE SCHEMA IF NOT EXISTS automation;

CREATE TABLE automation.scenario (
    id         BIGSERIAL PRIMARY KEY,
    house_id   BIGINT NOT NULL REFERENCES users.house(id) ON DELETE CASCADE,
    name       VARCHAR(255) NOT NULL,
    enabled    BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_scenario_house ON automation.scenario(house_id);

CREATE TABLE automation.rule (
    id          BIGSERIAL PRIMARY KEY,
    scenario_id BIGINT NOT NULL REFERENCES automation.scenario(id) ON DELETE CASCADE,
    device_id   BIGINT NOT NULL REFERENCES devices.device(id) ON DELETE CASCADE,
    condition   JSONB NOT NULL,
    action      JSONB NOT NULL,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_rule_scenario ON automation.rule(scenario_id);
CREATE INDEX idx_rule_device ON automation.rule(device_id);

-- ============================================================
-- Схема telemetry (Telemetry Service)
-- ============================================================
CREATE SCHEMA IF NOT EXISTS telemetry;

CREATE TABLE telemetry.telemetry_data (
    id          BIGSERIAL PRIMARY KEY,
    device_id   BIGINT NOT NULL, ## ссылка на устройство после перехода на микросервисы -> REFERENCES devices.device(id) ON DELETE CASCADE
    metric      VARCHAR(50) NOT NULL,
    value       NUMERIC NOT NULL,
    unit        VARCHAR(20),
    recorded_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_telemetry_device ON telemetry.telemetry_data(device_id);
CREATE INDEX idx_telemetry_device_time ON telemetry.telemetry_data(device_id, recorded_at DESC);

-- ============================================================
-- Схема catalog (Catalog & Commerce Service)
-- ============================================================
CREATE SCHEMA IF NOT EXISTS catalog;

CREATE TABLE catalog.module (
    id          BIGSERIAL PRIMARY KEY,
    name        VARCHAR(255) NOT NULL,
    description TEXT,
    price       NUMERIC(10, 2) NOT NULL DEFAULT 0,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE catalog.module_device_type (
    module_id      BIGINT NOT NULL REFERENCES catalog.module(id) ON DELETE CASCADE,
    device_type_id BIGINT NOT NULL REFERENCES devices.device_type(id) ON DELETE CASCADE,
    PRIMARY KEY (module_id, device_type_id)
);

-- ============================================================
-- Начальные данные (справочник типов устройств)
-- ============================================================
INSERT INTO devices.device_type (code, name) VALUES
    ('THERMOSTAT', 'Термостат'),
    ('RELAY',      'Реле'),
    ('LIGHT',      'Освещение'),
    ('GATE',       'Ворота')
ON CONFLICT (code) DO NOTHING;

COMMIT;
