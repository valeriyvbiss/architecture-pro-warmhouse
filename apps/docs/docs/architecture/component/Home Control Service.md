```puml
!include <C4/C4_Component>
title Home Control Service — Уровень компонентов
Container_Boundary(control, "Home Control Service") {
    Component(api, "API Controller", "Go/HTTP", "Приём команд управления")
    Component(handler, "Command Handler", "Go", "Обработка команды вкл/выкл")
    Component(state, "State Manager", "Go", "Текущее состояние устройств")
    Component(resolver, "Device Resolver", "Go", "Разрешение устройства через Device Service")
}
System_Ext(device_svc, "Device Service", "Реестр устройств")
ContainerDb(db, "PostgreSQL", "Схема control")
Rel(api, handler, "команда", "sync")
Rel(handler, resolver, "найти устройство", "sync")
Rel(resolver, device_svc, "запрос устройства", "REST")
Rel(handler, state, "обновить состояние", "sync")
Rel(state, db, "чтение/запись", "SQL")
```