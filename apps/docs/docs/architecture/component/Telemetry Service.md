```puml
!include <C4/C4_Component>
title Telemetry Service — Уровень компонентов
Container_Boundary(telemetry, "Telemetry Service") {
    Component(api, "API Controller", "Go/HTTP", "REST-эндпоинты чтения")
    Component(ingest, "Ingest Handler", "Go", "Приём потока показаний")
    Component(store, "Time-series Store", "Go", "Хранение показаний")
    Component(query, "Query Service", "Go", "Выборка текущей/исторической телеметрии")
}
ContainerDb(db, "PostgreSQL", "Схема telemetry")
Rel(ingest, store, "записать показание", "sync")
Rel(api, query, "запросить показания", "sync")
Rel(query, store, "чтение", "sync")
Rel(store, db, "чтение/запись", "SQL")
```