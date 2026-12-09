```puml
!include <C4/C4_Component>
title Identity & User Service — Уровень компонентов
Container_Boundary(identity, "Identity & User Service") {
    Component(api, "API Controller", "Go/HTTP", "REST-эндпоинты")
    Component(auth, "Auth Core", "Go", "Аутентификация и выдача токенов")
    Component(users, "User Repository", "Go", "Учётные записи и профили")
    Component(access, "Access Control", "Go", "Права доступа к домам")
}
ContainerDb(db, "PostgreSQL", "Схема users")
Rel(api, auth, "login/register", "sync")
Rel(api, users, "профиль", "sync")
Rel(auth, access, "проверить доступ", "sync")
Rel(auth, users, "данные пользователя", "sync")
Rel(users, db, "чтение/запись", "SQL")
Rel(access, db, "чтение/запись", "SQL")
```