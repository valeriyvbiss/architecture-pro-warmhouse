```puml
@startuml
!include <C4/C4_Component>

title Device Service — Уровень компонентов

Container_Boundary(device_svc, "Device Service") {
    Component(api, "Device API", "Go/HTTP", "REST-эндпоинты управления устройствами")
    Component(protocol, "Protocol Gateway", "Go", "Приём подключений MQTT/Zigbee и нормализация сообщений")
    Component(registry, "Device Registry", "Go", "Реестр устройств: регистрация, метаданные, привязка к дому")
    Component(state_mgr, "Device State Manager", "Go", "Текущее состояние каждого устройства: online/offline, последние показания, режим")
    Component(cmd, "Command Dispatcher", "Go", "Отправка команд на устройства и статусы их выполнения")
}

System_Ext(broker, "Message Broker", "MQTT", "Обмен сообщениями с устройствами")
ContainerDb(db, "PostgreSQL", "Схема devices")
ContainerDb(cache, "Redis", "Кэш состояний устройств")

Rel(api, registry, "зарегистрировать/обновить устройство", "sync")
Rel(api, state_mgr, "запросить состояние устройства", "sync")

Rel(protocol, state_mgr, "обновить состояние (по событиям устройств)", "async")
Rel(protocol, registry, "идентифицировать устройство", "sync")

Rel(state_mgr, cache, "читать/писать состояние", "sync")

Rel(cmd, state_mgr, "подтвердить смену состояния", "sync")
Rel(cmd, broker, "отправить команду", "async")
Rel(protocol, broker, "получать события", "async")

Rel(registry, db, "чтение/запись", "SQL")

@enduml


```