```puml
!include <C4/C4_Component>
title Automation Service — Уровень компонентов
Container_Boundary(automation, "Automation Service") {
    Component(api, "API Controller", "Go/HTTP", "REST-эндпоинты сценариев")
    Component(engine, "Rule Engine", "Go", "Вычисление условий и триггеров")
    Component(trigger, "Trigger Service", "Go", "Таймеры, расписания, события телеметрии")
    Component(executor, "Action Executor", "Go", "Запуск команд через Home Control")
}
ContainerDb(db, "PostgreSQL", "Схема automation")
Rel(api, engine, "создать/изменить сценарий", "sync")
Rel(engine, trigger, "зарегистрировать триггер", "sync")
Rel(trigger, engine, "событие сработало", "события")
Rel(engine, executor, "выполнить действие", "sync")
Rel(engine, db, "чтение/запись", "SQL")
Rel(trigger, db, "чтение/запись", "SQL")
```
