# Новая микросервисная архитектура «Тёплый дом»

Корень новой разработки. Здесь находятся микросервисы, выделенные из
монолита в рамках перехода к микросервисной архитектуре.

## Микросервисы

| Сервис | Директория | Назначение |
|---|---|---|
| API Gateway | `api-gateway/` | Единая точка входа, маршрутизация, аутентификация |
| Identity & User Service | `identity-service/` | Учётные записи, доступ к домам |
| Device Service | `device-service/` | Реестр, подключение, партнёрские протоколы |
| Home Control Service | `home-control-service/` | Команды: отопление, свет, ворота |
| Automation Service | `automation-service/` | Сценарии, правила, расписания |
| Telemetry Service | `telemetry-service/` | Приём и хранение показаний |
| Catalog & Commerce Service | `catalog-service/` | Каталог, комплекты, заказы |

## База данных

Общая СУБД PostgreSQL, схемы по сервисам. Миграции — в `db/migrations/`.

## Документация API

OpenAPI/AsyncAPI-спецификации — в `src/main/docs/docs/arhitecture/api/`.
