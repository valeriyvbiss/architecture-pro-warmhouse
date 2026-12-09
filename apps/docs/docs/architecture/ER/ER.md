```puml
@startuml
!theme plain
title ER-диаграмма — Экосистема «Тёплый дом» (логическая модель)

' ===== Схема users (Identity & User Service) =====
package "users" {
    entity "user" as user {
        * id : bigint <<PK>>
        --
        email : varchar <<UK>>
        password_hash : varchar
        full_name : varchar
        created_at : timestamp
    }

    entity "house" as house {
        * id : bigint <<PK>>
        --
        name : varchar
        address : varchar
        owner_id : bigint <<FK>>
    }
}

' ===== Схема devices (Device Service) =====
package "devices" {
    entity "device_type" as device_type {
        * id : bigint <<PK>>
        --
        code : varchar <<UK>>
        name : varchar
    }

    entity "device" as device {
        * id : bigint <<PK>>
        --
        house_id : bigint <<FK>>
        type_id : bigint <<FK>>
        serial_number : varchar <<UK>>
        status : varchar
        created_at : timestamp
    }
}

' ===== Схема control (Home Control Service) =====
package "control" {
    entity "command" as command {
        * id : bigint <<PK>>
        --
        device_id : bigint <<FK>>
        action : varchar
        payload : jsonb
        status : varchar
        created_at : timestamp
    }
}

' ===== Схема automation (Automation Service) =====
package "automation" {
    entity "scenario" as scenario {
        * id : bigint <<PK>>
        --
        house_id : bigint <<FK>>
        name : varchar
        enabled : boolean
    }

    entity "rule" as rule {
        * id : bigint <<PK>>
        --
        scenario_id : bigint <<FK>>
        device_id : bigint <<FK>>
        condition : jsonb
        action : jsonb
    }
}

' ===== Схема telemetry (Telemetry Service) =====
package "telemetry" {
    entity "telemetry_data" as telemetry {
        * id : bigint <<PK>>
        --
        device_id : bigint <<FK>>
        metric : varchar
        value : numeric
        unit : varchar
        recorded_at : timestamp
    }
}

' ===== Схема catalog (Catalog & Commerce Service) =====
package "catalog" {
    entity "module" as module {
        * id : bigint <<PK>>
        --
        name : varchar
        description : text
        price : numeric
    }

    entity "module_device_type" as module_type {
        * module_id : bigint <<FK>>
        * device_type_id : bigint <<FK>>
    }
}

' ===== Связи =====
user ||--o{ house : владеет
house ||--o{ device
device_type ||--o{ device
device ||--o{ command
house ||--o{ scenario
scenario ||--o{ rule
device ||--o{ rule
device ||--o{ telemetry
module ||--o{ module_type
device_type ||--o{ module_type

@enduml

```