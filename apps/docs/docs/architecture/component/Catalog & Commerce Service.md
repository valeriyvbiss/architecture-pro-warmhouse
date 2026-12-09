```puml
!include <C4/C4_Component>
title Catalog & Commerce Service — Уровень компонентов
Container_Boundary(catalog, "Catalog & Commerce Service") {
    Component(api, "API Controller", "Go/HTTP", "REST-эндпоинты")
    Component(catalogsvc, "Catalog", "Go", "Каталог модулей и комплектов")
    Component(orders, "Order Service", "Go", "Создание и статусы заказов")
    Component(notify, "Notification Sender", "Go", "Уведомления пользователям")
    Component(bundler, "Bundle Activator", "Go", "Активация комплекта после покупки")
}
ContainerDb(db, "PostgreSQL", "Схема catalog")
Rel(api, catalogsvc, "просмотр каталога", "sync")
Rel(api, orders, "оформить заказ", "sync")
Rel(orders, notify, "уведомить", "async")
Rel(orders, bundler, "комплект оплачен", "события")
Rel(catalogsvc, db, "чтение", "SQL")
Rel(orders, db, "чтение/запись", "SQL")
```