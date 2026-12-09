# Project_template

Это шаблон для решения проектной работы. Структура этого файла повторяет структуру заданий. Заполняйте его по мере работы над решением.

# Задание 1. Анализ и планирование

## 1. Изучение функциональности монолитного приложения

Текущее приложение компании «Тёплый дом» позволяет:

- **Управлять отоплением** — пользователь удалённо включает/выключает отопление в своём доме через веб-интерфейс.
- **Проверять температуру** — пользователь просматривает текущую температуру в доме.

Подключение системы отопления дома к системе выполняется вручную: каждая установка сопровождается выездом специалиста компании. Самостоятельно подключить датчик пользователь не может.

## 2. Анализ архитектуры монолитного приложения

### Основные особенности текущего приложения

| Параметр | Значение |
|---|---|
| Язык программирования | Go |
| База данных | PostgreSQL |
| Архитектурный стиль | Монолит |
| Взаимодействие компонентов | Синхронное, запросы обрабатываются последовательно |
| Масштабируемость | Ограничена — монолит нельзя масштабировать по частям |
| Развёртывание | Требует остановки всего приложения |

### Язык программирования: Go

Приложение написано на Go. Это подтверждается структурой репозитория: исходники лежат в `apps/smart_home/`, сервисная логика — в файлах вида `temperature_service.go`. Go обеспечивает статическую типизацию, удобную конкурентность (горутины) и сборку в единый бинарник, что характерно для монолитных систем.

### База данных: PostgreSQL

В качестве хранилища используется PostgreSQL. Это подтверждается файлом `docker-compose.yml`: сервис `postgres` собран на образе `postgres:16-alpine`, создаются база данных и пользователь `smarthome`. Монолит держит единое хранилище — вся работа с данными идёт через него.

### Монолитная архитектура

Все компоненты приложения — обработка HTTP-запросов, бизнес-логика и доступ к данным — находятся в рамках одного приложения и развёртываются как единое целое. Разделения на отдельные микросервисы нет.

### Взаимодействие между компонентами — синхронное

Запросы обрабатываются последовательно: клиент ожидает ответ, а каждый запрос проходит всю цепочку «контроллер → бизнес-логика → база данных» целиком, прежде чем будет обработан следующий. Из этого следуют два ограничения:

- **Ограниченная масштабируемость.** Монолит нельзя масштабировать избирательно. При росте нагрузки только на часть функций (например, на мониторинг температуры) приходится масштабировать приложение целиком, а не отдельный модуль.
- **Развёртывание с остановкой.** Любое обновление требует остановки всего приложения. Частичный или «сине-зелёный» деплой отдельных компонентов невозможен, и простой затрагивает все функции сразу.

### Взаимодействие с внешним миром

Монолит взаимодействует с внешним миром по двум направлениям:

- **Пользователи** — через веб-интерфейс (HTTPS): управление отоплением (включение/выключение) и просмотр текущей температуры.
- **Оборудование дома** (датчики температуры и реле отопления) — сервер запрашивает данные о температуре у датчиков и отправляет команды включения/выключения отопления на реле. Инициатива всегда исходит от сервера: оборудование само ничего не инициирует.

Перечисленные особенности и являются ограничениями монолита, которые обосновывают переход к новой архитектуре, построенной на принципах Domain-Driven Design.

## 3. Определение доменов и границы контекстов

При анализе монолита выделены следующие домены и ограниченные контексты. Каждый контекст соответствует целостной бизнес-способности и обладает собственной терминологией, данными и отвечает за один связный участок предметной области.

### Домен «Управление устройствами» (Device Management)

Отвечает за всё, что связано с оборудованием, установленным в домах: датчиками температуры и реле отопления.

- **Ответственность:** регистрация и подключение устройств, хранение их атрибутов (тип, идентификатор, привязка к дому), жизненный цикл устройства.
- **Ключевые сущности:** Устройство (Device), Датчик температуры (Temperature Sensor), Реле (Relay), Дом (Home).
- **Кто взаимодействует:** персонал компании — выполняет подключение устройств к системе (выезд специалиста на установку).
- **Граница:** в этом контексте не важно, *как* устройство исполняет команды, важно *какое* устройство подключено и к какому дому оно относится.

### Домен «Управление отоплением» (Heating Management)

Отражает бизнес-логику управления системой отопления.

- **Ответственность:** включение и выключение отопления, отправка команд на реле, отслеживание текущего состояния отопления.
- **Ключевые сущности:** Команда управления (Heating Command), Состояние отопления (Heating State), Режим (Mode).
- **Кто взаимодействует:** пользователь — удалённо включает/выключает отопление.
- **Граница:** контекст оперирует понятиями «включено/выключено» и «команда», а не физическим устройством — физика вынесена в домен устройств.

### Домен «Мониторинг температуры» (Temperature Monitoring)

Собирает и предоставляет данные о температуре в домах.

- **Ответственность:** приём показаний с датчиков, хранение истории, предоставление текущей температуры пользователю.
- **Ключевые сущности:** Показание (Temperature Reading), Датчик (Sensor), История измерений (Measurement History).
- **Кто взаимодействует:** сервер запрашивает данные у датчиков, а пользователь просматривает температуру через веб-интерфейс.
- **Граница:** контекст работает с «показаниями/измерениями», не интересуясь, кто и как управляет отоплением.

### Домен «Пользователи» (Users / Identity)

Обслуживает пользователей системы и их права.

- **Ответственность:** учётные записи пользователей, аутентификация, привязка пользователя к принадлежащим ему домам.
- **Ключевые сущности:** Пользователь (User), Дом (Home), Право доступа.
- **Кто взаимодействует:** пользователь и персонал компании.
- **Граница:** контекст отвечает на вопрос «кто и к каким домам имеет доступ», а не на вопрос «что происходит с отоплением».

### Сводная таблица доменов

| Домен | Ответственность | Ключевые сущности |
|---|---|---|
| Управление устройствами | регистрация и подключение датчиков и реле | Device, Sensor, Relay, Home |
| Управление отоплением | вкл/выкл отопления, команды на реле | Heating Command, Heating State |
| Мониторинг температуры | приём и просмотр показаний температуры | Temperature Reading, Sensor |
| Пользователи | учётные записи и права доступа к домам | User, Home, Access Right |

### Замечание о границах контекстов

Между контекстами прослеживаются зависимости, которые стоит учитывать при проектировании:

- «Управление отоплением» выдаёт команду, которую физически исполняет устройство из контекста «Управление устройствами».
- «Мониторинг температуры» получает данные от тех же устройств, которыми управляет «Управление устройствами».
- «Пользователи» связывает пользователя с домами, к которым относятся устройства и отопление.

## 4. Проблемы монолитного решения

- **Масштабируемость.** Монолит нельзя масштабировать по частям: при росте нагрузки на одну функцию (например, мониторинг температуры) приходится разворачивать приложение целиком.
- **Развёртывание.** Любое обновление требует полной остановки приложения — простой затрагивает все функции сразу, частичный деплой невозможен.
- **Связанность.** Обработка запросов, бизнес-логика и доступ к данным находятся в одном приложении, из-за чего изменения в одной части рискуют задеть остальные.
- **Синхронное взаимодействие.** Запросы обрабатываются последовательно — узкое место при высокой нагрузке и внешних задержках (опрос датчиков, ожидание команд реле).
- **Сложность внесения изменений.** Высокая связанность и единая кодовая база замедляют развитие и рефакторинг отдельных доменов.
- **Единая точка отказа.** Сбой в одном компоненте влияет на работу всего приложения.

## 5. Визуализация контекста системы — диаграмма C4

```markdown
[Контекст системы](http://127.0.0.1:8000/architecture/context/context/)
```

# Задание 2. Проектирование микросервисной архитектуры

В этом задании вам нужно предоставить только диаграммы в модели C4. Мы не просим вас отдельно описывать получившиеся микросервисы и то, как вы определили взаимодействия между компонентами To-Be системы. Если вы правильно подготовите диаграммы C4, они и так это покажут.

**Диаграмма контейнеров (Containers)**

```markdown
[Диаграмма контейнеров](http://127.0.0.1:8000/architecture/container/container/)
```

**Диаграммы компонентов (Components)**

```markdown
[API Gateway](http://127.0.0.1:8000/architecture/component/API%20Gateway/)
[Automation Service](http://127.0.0.1:8000/architecture/component/Automation%20Service/)
[Catalog & Commerce Service](http://127.0.0.1:8000/architecture/component/Catalog%20%26%20Commerce%20Service/)
[Device Service](http://127.0.0.1:8000/architecture/component/Device%20Service/)
[Home Control Service](http://127.0.0.1:8000/architecture/component/Home%20Control%20Service/)
[Identity & User Service](http://127.0.0.1:8000/architecture/component/Identity%20%26%20User%20Service/)
[Telemetry Service](http://127.0.0.1:8000/architecture/component/Telemetry%20Service/)
```

**Диаграмма кода (Code)**

```markdown
[Code](http://127.0.0.1:8000/architecture/code/code/)
```

TODO
# Задание 3. Разработка ER-диаграммы

```markdown
[ER-диаграмма](http://127.0.0.1:8000/architecture/ER/ER/)
```

# Задание 4. Создание и документирование API

## 1. Тип API

В экосистеме «Тёплый дом» используются **два типа API** в зависимости от характера взаимодействия между микросервисами:

### REST API (синхронное взаимодействие)

Используется для запросов, где клиенту нужен **немедленный ответ**:

| Микросервис | Назначение |
|---|---|
| Device Service | Получение информации об устройстве, обновление состояния, отправка команд |
| Telemetry Service | Получение текущего показания и истории измерений |
| Identity Service | Регистрация пользователей, управление домами |
| Home Control Service | Управление устройствами дома |

**Почему REST:** клиент (другой микросервис или API Gateway) ожидает синхронный ответ — например, «устройство найдено» или «команда отправлена». REST/OpenAPI идеально подходит для такого взаимодействия.

### AsyncAPI (асинхронное взаимодействие)

Используется для событий, где клиенту **не нужно ждать ответа немедленно**:

| Топик MQTT | Назначение |
|---|---|
| `telemetry/readings` | Публикация показаний датчиков (температура, влажность) |
| `devices/{id}/commands` | Отправка команд устройствам |

**Почему AsyncAPI:** датчики публикуют показания непрерывно, и потребителям (Telemetry Service, Automation Service) не нужен мгновенный ответ. Асинхронная модель через MQTT разгружает систему и позволяет обрабатывать события по мере поступления.

## 2. Документация API

### REST API (OpenAPI/Swagger)

| Микросервис | Документация | Эндпоинты |
|---|---|---|
| Device Service | [device-service.yaml](docs/arhitecture/api/device-service.yaml) | `GET /devices/{id}`, `PATCH /devices/{id}/state`, `POST /devices/{id}/commands` |
| Telemetry Service | [telemetry-service.yaml](docs/arhitecture/api/telemetry-service.yaml) | `GET /telemetry/devices/{id}/current`, `GET /telemetry/devices/{id}/history` |

### AsyncAPI (MQTT)

| Документация | Топики |
|---|---|
| [mqtt-asyncapi.yaml](docs/arhitecture/api/mqtt-asyncapi.yaml) | `telemetry/readings`, `devices/{id}/commands` |

## Контракты взаимодействия

### Device Service — получение устройства

**Запрос:**
GET /devices/{deviceId}

**Ответ (200 OK):**
```json
{
    "id": 1,
    "house_id": 1,
    "type_id": 1,
    "serial_number": "SN-TEST-001",
    "status": "ONLINE"
}
```
Коды ответа:

200 — устройство найдено
404 — устройство не найдено
500 — ошибка сервера

Device Service — отправка команды

Запрос:
```
POST /devices/{deviceId}/commands
Content-Type: application/json

{
    "action": "TURN_ON"
}
```

Ответ (202 Accepted):

  ```
{
    "device_id": 1,
    "action": "TURN_ON",
    "status": "SENT"
}
```

Коды ответа:

202 — команда принята и отправлена
404 — устройство не найдено
500 — ошибка публикации в MQTT

Telemetry Service — текущее показание

Запрос:

```
GET /telemetry/devices/{deviceId}/current
```
Ответ (200 OK):

```json
{
    "device_id": 1,
    "metric": "temperature",
    "value": 22.5,
    "unit": "celsius",
    "timestamp": "2026-12-09T00:00:00Z"
}
```
Коды ответа:

200 — показание найдено
404 — показание не найдено
500 — ошибка сервера
MQTT — публикация показания

Топик: telemetry/readings

Сообщение:

```json
{
    "device_id": 1,
    "metric": "temperature",
    "value": 30.0,
    "unit": "celsius"
}
```
MQTT — команда устройству

Топик: devices/{deviceId}/commands

Сообщение:
```json
{
    "device_id": 1,
    "action": "TURN_ON",
    "payload": {
        "target_temp": 24.0
    }
}
```

Расположение файлов

```text
src/main/docs/docs/arhitecture/api/
├── device-service.yaml        # OpenAPI (Device Service)
├── telemetry-service.yaml     # OpenAPI (Telemetry Service)
└── mqtt-asyncapi.yaml         # AsyncAPI (MQTT)

```
Как проверить документацию
OpenAPI (Swagger)
Открыть в Swagger Editor:

https://editor.swagger.io/
AsyncAPI
Открыть в AsyncAPI Studio:

https://studio.asyncapi.com/

# Задание 5. Работа с Docker и docker-compose

## Цель

Научиться упаковывать приложение в Docker, настраивать docker-compose и проверять работу сервисов через API.

## Что нужно сделать

1. Создать простое приложение `temperature-api`, которое при запросе `/temperature?location=` отдаёт рандомное значение температуры.
2. Упаковать приложение в Docker и добавить в docker-compose (порт по умолчанию — 8081).
3. Добавить в docker-compose настройки для запуска PostgreSQL с скриптом инициализации `./smart_home/init.sql`.
4. Проверить работу через Postman-коллекцию `smarthome-api.postman_collection.json` (Create Sensor, Get All Sensors).

## Требования к temperature-api

### Эндпоинты

| Эндпоинт | Метод | Описание |
|---|---|---|
| `/temperature?location=` | GET | Рандомное значение температуры по локации |
| `/temperature/{id}` | GET | Рандомное значение температуры по id датчика |

### Логика сопоставления location ↔ sensorId

```go
// If no location is provided, use a default based on sensor ID
if location == "" {
    switch sensorID {
    case "1":
        location = "Living Room"
    case "2":
        location = "Bedroom"
    case "3":
        location = "Kitchen"
    default:
        location = "Unknown"
    }
}
// If no sensor ID is provided, generate one based on location
if sensorID == "" {
    switch location {
    case "Living Room":
        sensorID = "1"
    case "Bedroom":
        sensorID = "2"
    case "Kitchen":
        sensorID = "3"
    default:
        sensorID = "0"
    }
}
```

### Формат ответа

```json
{
    "value": 22.5,
    "unit": "°C",
    "timestamp": "2026-12-09T00:00:00Z",
    "location": "Living Room",
    "status": "active",
    "sensor_id": "1",
    "sensor_type": "temperature",
    "description": "mock temperature data"
}
```

### Структура проекта

```text
apps/
├── smart_home/                    # Монолит (Sensor Management API)
│   ├── main.go
│   ├── init.sql                   # Скрипт инициализации БД
│   └── ...
├── temperature-api/               # Имитация датчика температуры
│   ├── main.go
│   └── Dockerfile
├── docker-compose.yml             # Docker Compose (монолит + temperature-api + postgres)
├── smarthome-api.postman_collection.json
├── test/
│    └── run-tests-task5.ps1       # Тест-скрипт
├── init-all-for-test.ps1          # Скрипт инициализации данных
```

## Запуск

1. Перейти в директорию `apps`:

   ```text
   cd apps
   ```

2. Запустить все сервисы:

   ```text
   docker compose up -d
   ```

3. Проверить статус:

   ```text
   docker compose ps
   ```

Должны быть `Up`:

- `postgres`
- `temperature-api`
- `app` (монолит)

## Проверка работы

### temperature-api

```text
# По локации
Invoke-RestMethod "http://localhost:8081/temperature?location=Living%20Room"
# По sensorId
Invoke-RestMethod "http://localhost:8081/temperature?sensorId=1"
# Без параметров
Invoke-RestMethod "http://localhost:8081/temperature"
```

### Монолит (Sensor Management)

```text
  # Создать датчик
  Invoke-RestMethod -Method Post -Uri "http://localhost:8080/api/v1/sensors" -ContentType "application/json" -Body '{"name":"Living Room Temperature","type":"temperature","location":"Living Room","unit":"°C"}'
  # Получить все датчики
  Invoke-RestMethod "http://localhost:8080/api/v1/sensors"
```

### Инициализация данных

```text
cd apps
.\init-all-for-test.ps1
```

Скрипт:

- Очищает таблицу `sensors`.
- Запускает контейнеры.
- Создаёт тестовые датчики.

## Тестирование

### Автоматизированный тест-скрипт

```text
cd apps
.\test\run-tests-task5.ps1
```

Скрипт проверяет:

- Запуск контейнеров (`temperature-api`, `postgres`, монолит).
- Рандомность значений температуры (10 вызовов).
- Диапазон значений (18–25 °C).
- Логику `location` ↔ `sensorId`.
- CRUD-операции монолита (Create, Get, Update, Delete).
- Интеграцию монолита с `temperature-api`.

### Postman-коллекция

Импортируйте `smarthome-api.postman_collection.json` в Postman и выполните:

- **Create Sensor** — создание датчика.
- **Get All Sensors** — получение всех датчиков.

При каждом вызове Get All Sensors должно отображаться разное значение температуры.

## Примечания

- Порт `temperature-api` — 8081.
- Порт монолита — 8080.
- PostgreSQL — пользователь `smarthome`, пароль `smarthome`, БД `smarthome`.
- Рандомная температура — в диапазоне 18–25 °C.
- Сборка без кэша — `docker compose build --no-cache temperature-api` (при изменении кода).


# Задание 6. Разработка MVP
# Умный дом: монолит и микросервисы

## О проекте

Монолитное приложение «Умный дом» выросло в гибридную архитектуру: монолит
продолжает обслуживать датчики, а прикладные домены вынесены в микросервисы.

Система держится на трёх принципах:

1. **Одна база данных** — `smarthome-postgres`, общая для монолита и микросервисов.
2. **Один MQTT-брокер** — `warmhouse-mqtt`, общий транспорт событий.
3. **Одна сеть** — `warmhouse-network`, компоненты обращаются друг к другу
по именам контейнеров.

## Выбор технологического стека

Выбор технологического стека. 

Все бизнес-сервисы реализуются на Go — языке текущего монолита. 

Основания: 
- систему эксплуатирует команда поддержки из 10 человек, и однородный парк 
  сервисов с одинаковыми логами, метриками и процедурой деплоя снижает стоимость эксплуатации; 
- ни одна из бизнес-задач (управление устройствами, сценарии, телеметрия, каталог) не требует возможностей, 
  недоступных в Go; 
- команда разработки из 5 человек не может сопровождать несколько технологических стеков. 
  Изоляция сервисов обеспечивается не различием языков, а архитектурными границами: отдельные схемы PostgreSQL с 
  раздельными ролями, контракт-первый обмен по OpenAPI, запрет на общий доменный код. 
  Появление задачи, требующей иного стека, оформляется отдельным решением; 
  до этого момента стек остаётся гомогенным.

---

## Компоненты

**Стек `apps`** — монолит и инфраструктура:

- `smarthome-app` — монолит на Go, порт 8080. Опрашивает `temperature-api`
и публикует показания в MQTT.
- `temperature-api` — mock-сервис температуры, порт 8081.
- `smarthome-postgres` — PostgreSQL 16, порт 5432. Единая БД.

**Стек `src/main`** — брокер и микросервисы:

- `warmhouse-mqtt` — Mosquitto 2, порты 1883 и 9001.
- `warmhouse-api-gateway` — единая точка входа, порт 8090 (внутри 8080).
- `warmhouse-identity` — пользователи и дома, порт 8091 (внутри 8081).
- `warmhouse-device` — устройства и команды, порт 8082.
- `warmhouse-control` — управление устройствами, порт 8083.
- `warmhouse-automation` — правила автоматизации, порт 8084.
- `warmhouse-telemetry` — приём и хранение показаний, порт 8085.
- `warmhouse-catalog` — каталог товаров и сценариев, порт 8086.

У `api-gateway` и `identity` внешний порт отличается от внутреннего. `PORT`
внутри контейнера должен совпадать с внутренним портом маппинга, иначе Gateway
ответит `connection was closed unexpectedly`.

### Схема развёртывания

```mermaid
graph LR
    subgraph APPS["Стек apps"]
        APP["smarthome-app 8080"]
        TAPI["temperature-api 8081"]
        PG[("smarthome-postgres 5432")]
    end

    subgraph MAIN["Стек src/main"]
        MQTT["warmhouse-mqtt 1883"]
        GW["warmhouse-api-gateway 8090"]
        IDN["warmhouse-identity 8091"]
        DEV["warmhouse-device 8082"]
        CTRL["warmhouse-control 8083"]
        AUTO["warmhouse-automation 8084"]
        TEL["warmhouse-telemetry 8085"]
        CAT["warmhouse-catalog 8086"]
    end

    APP --> TAPI
    APP --> PG
    APP --> MQTT
    MQTT --> TEL
    MQTT --> AUTO
    TEL --> PG
    IDN --> PG
    DEV --> PG
    CTRL --> PG
    AUTO --> PG
    CAT --> PG
    GW --> IDN
    GW --> DEV
    GW --> CTRL
    GW --> TEL
```

---

## Потоки данных

### Телеметрия

1. Клиент делает `GET /api/v1/sensors` на монолит, порт 8080.
2. Монолит опрашивает `temperature-api`, порт 8081, по каждому датчику.
3. Монолит публикует показание в топик `telemetry/readings`.

Сообщение забирают из брокера два сервиса:

- `warmhouse-telemetry` — пишет показание в таблицу `telemetry.telemetry_data`;
- `warmhouse-automation` — проверяет правила и при срабатывании публикует
команду в топик `devices/{id}/commands`.

```mermaid
sequenceDiagram
    autonumber
    participant C as Клиент
    participant APP as "Монолит 8080"
    participant TAPI as "temperature-api 8081"
    participant MQTT as "warmhouse-mqtt 1883"
    participant TEL as "telemetry-service 8085"
    participant AUTO as "automation-service 8084"
    participant DB as "postgres 5432"

    C->>APP: GET /api/v1/sensors
    APP->>TAPI: запрос температуры
    TAPI-->>APP: value, unit, location
    APP->>MQTT: publish telemetry/readings
    APP-->>C: JSON со списком датчиков
    MQTT->>TEL: сообщение telemetry/readings
    TEL->>DB: INSERT в telemetry.telemetry_data
    MQTT->>AUTO: сообщение telemetry/readings
    AUTO->>AUTO: проверка правил
    AUTO->>MQTT: publish devices/id/commands
```

Формат сообщения в `telemetry/readings`:

```json
{
  "device_id": 2,
  "metric": "temperature",
  "value": 21.93,
  "unit": "celsius"
}
```

### Клиентские запросы

Клиент не ходит в сервисы напрямую, только через Gateway.

```mermaid
graph LR
    C["Клиент"] --> GW["warmhouse-api-gateway 8090"]
    GW -->|"users и houses"| IDN["identity-service 8081"]
    GW -->|devices| DEV["device-service 8082"]
    GW -->|control| CTRL["home-control-service 8083"]
    GW -->|telemetry| TEL["telemetry-service 8085"]

```

---

## Запуск

Нужен Docker Desktop с Compose v2. Свободные порты: 5432, 8080–8086, 8090, 8091,
1883, 9001.

Порядок важен. Брокер объявлен в стеке микросервисов, а монолит подключается
к нему по имени `warmhouse-mqtt`. Если запустить монолит первым, он стартует
без брокера и напишет в лог `MQTT connection error`.

```mermaid
graph TD
    S1["Шаг 1: cd src/main → docker compose up -d --build"] --> S2["Сеть warmhouse-network, брокер warmhouse-mqtt и микросервисы"]
    S2 --> S3["Шаг 2: cd ../../../apps → docker compose up -d --build"]
    S3 --> S4["smarthome-postgres, smarthome-app и temperature-api"]
    S4 --> S5["Проверка: 11 контейнеров Up, брокер Up healthy"]
```

```powershell
# Шаг 1. Брокер и микросервисы — создают сеть и брокер
cd src/main
docker compose up -d --build

# Шаг 2. Общая БД, монолит, temperature-api
cd ../../../apps
docker compose up -d --build
```

Если монолит уже работал до появления брокера, перезапусти его:

```powershell
docker compose -f apps/docker-compose.yml restart app
```

Проверка:

```powershell
docker ps --format "table {{.Names}}\t{{.Status}}\t{{.Ports}}"
```

Ожидается 11 контейнеров `Up`, брокер в статусе `Up (healthy)`.

---

## Переменные окружения

Основные адреса, по которым компоненты находят друг друга:

```
DATABASE_URL = postgres://smarthome:smarthome@smarthome-postgres:5432/smarthome
MQTT_BROKER_URL = tcp://warmhouse-mqtt:1883
TEMPERATURE_API_URL = http://temperature-api:8081
DEVICE_SERVICE_URL = http://device-service:8082
TELEMETRY_SERVICE_URL = http://telemetry-service:8085
```

Все они указывают на имена контейнеров внутри `warmhouse-network`.

Частая ошибка: значения в compose пишутся без вложенных кавычек.

```yaml
MQTT_BROKER_URL: tcp://warmhouse-mqtt:1883  # правильно
MQTT_BROKER_URL: '"tcp://warmhouse-mqtt:1883"'  # кавычки попадут внутрь контейнера
```

Второй вариант ломает клиент ошибкой `no servers defined to connect to`.

---

## База данных

БД инициализируется скриптами из `apps/db/`. Postgres выполняет их в алфавитном
порядке и только один раз, при первом создании volume `postgres_data`.

- `01-smarthome.sql` — таблица `public.sensors`, монолит;
- `02-microservices.sql` — схемы `users`, `devices`, `control`, `automation`,
`telemetry`, `catalog`.

```mermaid
graph LR
    INIT["docker-entrypoint-initdb.d в apps/db"] --> F1["01-smarthome.sql"]
    INIT --> F2["02-microservices.sql"]
    F1 --> T1[("public.sensors")]
    F2 --> T2[("users devices control automation telemetry catalog")]
    T1 --> PG[("smarthome-postgres")]
    T2 --> PG
```

Монтирование в `apps/docker-compose.yml`:

```yaml
volumes:
  - postgres_data:/var/lib/postgresql/data
  - ./db:/docker-entrypoint-initdb.d:ro
```

Пересоздать БД с нуля:

```powershell
cd apps
docker compose down -v
docker compose up -d
```

Применить скрипт микросервисов к уже существующей БД. Init сам не перезапустится,
поэтому прогоняем файл вручную, сообщения `already exists` ожидаемы:

```powershell
cd apps
docker compose exec -T postgres psql -U smarthome -d smarthome `
  -f /docker-entrypoint-initdb.d/02-microservices.sql
```

### Почему у telemetry_data нет внешнего ключа

Таблица `telemetry.telemetry_data` создаётся без FK на `devices.device`, и это
осознанно: у монолита свой реестр устройств в `public.sensors`, у микросервисов
свой в `devices.device`. `device_id`, приходящий из монолита, не обязан там
существовать.

```mermaid
graph LR
    S["public.sensors (id: 2, 3, 4, 5)"] -->|device_id| TD[("telemetry.telemetry_data")]
    D["devices.device — свой реестр"] -.->|"FK намеренно отсутствует"| TD
```

Пока FK существовал, каждая вставка падала с ошибкой
`violates foreign key constraint "telemetry_data_device_id_fkey"`.

Проверка, что constraint действительно нет:

```powershell
docker compose exec -T postgres psql -U smarthome -d smarthome `
  -c "\d telemetry.telemetry_data"
```

В выводе не должно быть блока `Foreign-key constraints`.

---

## API Gateway

Единая точка входа, проксирует по префиксу пути.

| Префикс | Сервис |
|---|---|
| `/users`, `/houses` | identity-service |
| `/devices` | device-service |
| `/control` | home-control-service |
| `/telemetry` | telemetry-service |

```powershell
Invoke-RestMethod "http://localhost:8090/health"
# service status
# api-gateway ok
```

Два момента:

- `catalog-service` через Gateway не проксируется, обращайтесь на порт 8086 напрямую;
- ответ 404 с телом `DEVICE_NOT_FOUND` или `TELEMETRY_NOT_FOUND` не означает поломку
Gateway. Запрос дошёл до сервиса, тот просто не нашёл запись.

---

## Проверка интеграции

```mermaid
graph TD
    A["Запрос GET на монолит 8080"] --> B["Публикация в MQTT"]
    B --> C["INSERT в telemetry.telemetry_data"]
    C --> D["Чтение через Gateway 8090"]
    D --> E{"12 из 12 PASS?"}
    E -->|да| F["Интеграция работает"]
    E -->|нет| G["Смотреть логи монолита, telemetry и таблицу в БД"]
```

Ручная сквозная проверка:

```powershell
# 1. Триггерим публикацию
Invoke-RestMethod "http://localhost:8080/api/v1/sensors" | Out-Null
Start-Sleep -Seconds 2

# 2. Монолит опубликовал
docker compose -f apps/docker-compose.yml logs app --tail 5 2>&1 |
  Select-String "published reading to telemetry/readings"

# 3. Telemetry принял без ошибок
docker logs warmhouse-telemetry --tail 20 2>&1 | Select-String "insert reading error"

# 4. Данные дошли до БД
docker compose -f apps/docker-compose.yml exec -T postgres psql -U smarthome `
  -d smarthome -c "SELECT device_id, metric, value, unit, recorded_at FROM telemetry.telemetry_data ORDER BY id DESC LIMIT 5;"

# 5. Читаем через Gateway
Invoke-RestMethod "http://localhost:8090/telemetry/devices/2/current"
```

Автотест: 12 проверок в трёх группах — инфраструктура, MQTT-подключение,
публикация и запись в БД.

```powershell
cd apps
.\test\run-integration-test.ps1
```

Ожидаемый результат — 12 из 12 PASS.



## Остановка

```mermaid
graph LR
    D1["docker compose down в apps"] --> D2["Контейнеры остановлены, данные сохранены"]
    D3["docker compose down -v в apps"] --> D4["Volume postgres_data удалён, БД пересоздастся с нуля"]
```

```powershell
# Без потери данных
cd apps && docker compose down
cd ../../src/main && docker compose down

# С удалением БД, volume объявлен в apps
cd apps && docker compose down -v
```

Сеть `warmhouse-network` объявлена как `external: true` в обоих стеках и создаётся
при первом `up`. Пересоздать вручную:

```powershell
docker network create warmhouse-network
```

---

## Чек-лист приёмки

- [ ] `docker ps` показывает 11 контейнеров в статусе `Up`, брокер `Up (healthy)`.
- [ ] `GET /api/v1/sensors` возвращает JSON со списком датчиков.
- [ ] В логах монолита есть `published reading to telemetry/readings`.
- [ ] В логах `warmhouse-telemetry` нет `insert reading error`.
- [ ] В `telemetry.telemetry_data` появляются новые строки.
- [ ] `GET localhost:8090/telemetry/devices/2/current` отдаёт 200.
- [ ] `.\test\run-integration-test.ps1` даёт 12 из 12 PASS.