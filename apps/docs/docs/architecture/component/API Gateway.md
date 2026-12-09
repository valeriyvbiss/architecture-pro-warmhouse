```puml
!include <C4/C4_Component>
title API Gateway — Уровень компонентов
Container_Boundary(gw, "API Gateway") {
    Component(router, "Router", "Go", "Маршрутизация запросов к сервисам")
    Component(authn, "AuthN Filter", "Go", "Проверка токена на входе")
    Component(ratelimit, "Rate Limiter", "Go", "Ограничение частоты запросов")
    Component(metrics, "Metrics Exporter", "Go", "Метрики и tracing")
}
Rel(router, authn, "проверить перед прокси", "sync")
Rel(router, ratelimit, "лимит запросов", "sync")
Rel(router, metrics, "инструментирование", "async")
```
