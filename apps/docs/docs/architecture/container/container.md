```puml
@startuml
!include <C4/C4_Container>
SHOW_PERSON_OUTLINE()

title Экосистема «Тёплый дом» — Уровень контейнеров (To-Be)

Person(user, "Пользователь", "Управляет домом в режиме самообслуживания")
Person(cs, "Служба поддержки", "Помогает настраивать систему")

System_Boundary(ecosystem, "Экосистема умного дома") {
    Container(api, "API Gateway", "Go", "Единая точка входа, маршрутизация, аутентификация")
    Container(identity, "Identity & User Service", "Go", "Учётные записи, доступ к домам")
    Container(device, "Device Service", "Go", "Реестр, подключение, партнёрские протоколы")
    Container(control, "Home Control Service", "Go", "Команды: отопление, свет, ворота")
    Container(automation, "Automation Service", "Go", "Сценарии, правила, расписания")
    Container(telemetry, "Telemetry Service", "Go", "Приём и хранение показаний")
    Container(catalog, "Catalog & Commerce Service", "Go", "Каталог, комплекты, заказы, уведомления")
    ContainerDb(db, "PostgreSQL", "Общая СУБД", "Схемы по сервисам: users, devices, control, automation, telemetry, catalog")
    Container(broker, "Message Broker", "MQTT", "Обмен сообщениями с устройствами")
}

System_Ext(surveillance, "Surveillance (внешний)", "Видеонаблюдение — партнёрский сервис")
System_Ext(partners, "Устройства партнёров", "Датчики, реле, лампы, ворота")

Rel(user, api, "Работает с системой", "HTTPS")
Rel(cs, api, "Поддержка пользователей", "HTTPS")
Rel(api, identity, "Запросы/команды", "REST")
Rel(api, device, "Запросы/команды", "REST")
Rel(api, control, "Команды управления", "REST")
Rel(api, automation, "Сценарии", "REST")
Rel(api, telemetry, "Просмотр телеметрии", "REST")
Rel(api, catalog, "Каталог и заказы", "REST")
Rel(automation, control, "Исполнение шага сценария", "REST/события")
Rel(control, device, "Команда на устройство", "REST")
Rel(device, broker, "Отправка команд", "MQTT")
Rel(broker, device, "События/показания устройств", "MQTT")
Rel(partners, broker, "Подключение устройств", "MQTT/Zigbee")
Rel(broker, partners, "Команды на устройства", "MQTT/Zigbee")
Rel(device, telemetry, "Показания датчиков", "события")
Rel(catalog, automation, "Активация комплекта", "события")
Rel(surveillance, api, "Видеодоступ", "HTTPS")
Rel(identity, db, "чтение/запись", "SQL")
Rel(device, db, "чтение/запись", "SQL")
Rel(control, db, "чтение/запись", "SQL")
Rel(automation, db, "чтение/запись", "SQL")
Rel(telemetry, db, "чтение/запись", "SQL")
Rel(catalog, db, "чтение/запись", "SQL")

@enduml

```