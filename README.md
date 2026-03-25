[![Review Assignment Due Date](https://classroom.github.com/assets/deadline-readme-button-22041afd0340ce965d47ae6ef1cefeee28c7c493a6346c4f15d667ab976d596c.svg)](https://classroom.github.com/a/xR-tWBKa)

# Room Booking Service

Сервис бронирования переговорок.

Реализовано:
- управление переговорками
- создание расписания доступности
- ленивое создание слотов на дату запроса
- бронирование и отмена бронирования
- JWT-авторизация через `/dummyLogin`
- дополнительные эндпоинты `/register` и `/login`
- опциональное создание conference link через mock внешнего сервиса

## Стек

- Go 1.25
- PostgreSQL 16
- Docker Compose
- goose для миграций
- OpenAPI contract-first через `api.yaml` + `oapi-codegen`

## Архитектура

Использован clean architecture:

- `internal/domain` — доменные сущности и ошибки
- `internal/usecase` — бизнес-логика
- `internal/repository` — интерфейсы репозиториев
- `internal/repository/postgres` — реализации для PostgreSQL
- `internal/transport/http` — роутер, middleware, handlers, OpenAPI transport layer
- `cmd/api/main.go` — composition root

Generated-код из `oapi-codegen` лежит в `internal/transport/http/openapi` и используется только как транспортный слой. Доменные сущности остаются основными для use case и repository слоёв.

## Как запустить

```bash
make up
```
или как указано в Task.md

```
docker-compose up --build
```

Сервис будет доступен на `http://localhost:8080`.

Для остановки:

```bash
make down
```

Для наполнения БД тестовыми данными:

```bash
make seed
```

`make seed` создаёт:
- тестовых пользователей `admin` и `user`
- 2 переговорки
- расписания
- слоты на завтрашнюю дату в UTC
- активную и отменённую брони

## Авторизация

Основной обязательный способ авторизации для проверки задания:

```bash
curl -X POST http://localhost:8080/dummyLogin \
  -H "Content-Type: application/json" \
  -d '{"role":"admin"}'
```

или

```bash
curl -X POST http://localhost:8080/dummyLogin \
  -H "Content-Type: application/json" \
  -d '{"role":"user"}'
```

`/dummyLogin` возвращает JWT с фиксированными пользователями:
- `admin` -> `00000000-0000-0000-0000-000000000001`
- `user` -> `00000000-0000-0000-0000-000000000002`

Токен нужно передавать так:

```bash
Authorization: Bearer <jwt>
```

Дополнительно реализованы:
- `POST /register`
- `POST /login`

Если вы открываете `api.yaml` в Swagger Editor / Postman / Insomnia, используйте полученный JWT как Bearer token.

## Решение задачи

### 1. Генерация слотов

Выбран подход lazy materialization:
- при `GET /rooms/{roomId}/slots/list?date=YYYY-MM-DD` сервис читает расписание переговорки
- если на эту дату слоты ещё не были материализованы, он создаёт их в БД
- после этого возвращает только свободные слоты

### 2. Время и даты

Все даты и время в системе хранятся и передаются в UTC.

- `schedule.startTime` и `schedule.endTime` интерпретируются как время суток в UTC
- `slot.start` и `slot.end` хранятся как `TIMESTAMPTZ` в UTC
- `bookings/my` возвращает только будущие брони относительно текущего UTC-времени

### 3. Защита от двойного бронирования

Защита сделана не только в коде, но и на уровне БД.

В PostgreSQL используется частичный уникальный индекс:

```sql
CREATE UNIQUE INDEX bookings_active_slot_uq
    ON bookings (slot_id)
    WHERE status = 'active';
```

Это гарантирует, что у одного слота может быть только одна активная бронь даже при гонках.

Дополнительно для слотов есть ограничение на пересечение интервалов внутри одной переговорки:

```sql
EXCLUDE USING GIST (
    room_id WITH =,
    tstzrange(start_time, end_time, '[)') WITH &&
);
```

### 4. Conference link

Если в `POST /bookings/create` передать `createConferenceLink: true`, сервис делает запрос в mock внешнего conference service и сохраняет полученную ссылку в брони.

Принятое поведение при сбоях:
- если conference service недоступен или отвечает ошибкой, бронь не создаётся
- если conference link не удалось получить, операция считается неуспешной целиком
- если ссылка была получена, но потом вставка брони в БД не удалась, запрос завершается ошибкой; для mock-сервиса это приемлемо, так как он не хранит состояние.

## Роли и доступ

- `admin`
  - `POST /rooms/create`
  - `POST /rooms/{roomId}/schedule/create`
  - `GET /bookings/list`
- `user`
  - `POST /bookings/create`
  - `POST /bookings/{bookingId}/cancel`
  - `GET /bookings/my`
- `admin` и `user`
  - `GET /rooms/list`
  - `GET /rooms/{roomId}/slots/list`
- без авторизации
  - `GET /_info`
  - `POST /dummyLogin`
  - `POST /register`
  - `POST /login`

## OpenAPI

Контракт API лежит в [api.yaml](api.yaml).

Кодогенерация transport-слоя выполнена через `oapi-codegen`. Контракт является основным источником правды для HTTP API.

Swagger UI внутри сервиса не поднимался. Для интерактивной проверки можно:
- открыть `api.yaml` в Swagger Editor
- импортировать `api.yaml` в Postman / Insomnia

## Логирование

Сейчас в проекте есть базовое логирование через стандартный пакет `log`:
- старт и остановка API
- запуск mock conference service
- выполнение `seed`
- логирование HTTP-запросов на transport-уровне

Для HTTP-запросов пишутся:
- `method`
- `path`
- `status`
- `duration`

## Тесты

Юнит-тесты написаны для use case слоя:
- `room`
- `schedule`
- `slot`
- `auth`
- `booking`

Есть интеграционный / E2E тест основного сценария:
- `dummyLogin`
- создание комнаты
- создание расписания
- получение слотов
- создание брони
- повторное бронирование с `409`
- отмена брони

Запуск всех тестов:

```bash
GOCACHE=/tmp/go-cache go test ./...
```

Покрытие по use case пакетам:
- `auth` — `84.7%`
- `booking` — `83.9%`
- `room` — `89.5%`
- `schedule` — `75.5%`
- `slot` — `82.6%`

Текущее общее покрытие по всему проекту заметно ниже, потому что transport/platform/cmd слои отдельно не тестировались.

Запуск E2E-теста по живому сервису:

```bash
E2E_BASE_URL=http://localhost:8080 GOCACHE=/tmp/go-cache go test ./tests -run TestE2EBookingFlow -count=1 -v
```

## Нагрузочное тестирование

Добавлен простой воспроизводимый сценарий нагрузки на `GET /rooms/{roomId}/slots/list`.

Запуск:

```bash
make loadtest
```

Скрипт лежит в [scripts/loadtest_slots.sh](scripts/loadtest_slots.sh).

Локальный замер:
- `200` запросов
- `20` одновременных клиентов
- `0` ошибок
- `avg_ms: 8.28`
- `p95_ms: 18.83`
- `max_ms: 42.81`

## Линтер

Добавлена конфигурация `.golangci.yaml`.

Используемые линтеры:
- `errcheck`
- `gosimple`
- `govet`
- `ineffassign`
- `staticcheck`
- `unused`

Запуск, если `golangci-lint` установлен локально:

```bash
golangci-lint run
```

## Что выполнено из дополнительных заданий

Сделано:
- регистрация и авторизация по email/паролю
- опциональное создание ссылки на конференцию через mock service
- `Makefile` с `make up` и `make seed`
- нагрузочное тестирование
- конфигурация линтера

## Команды для ручной проверки

```bash
docker-compose up --build -d
curl -i http://localhost:8080/_info
make seed

curl -s http://localhost:8080/dummyLogin \
  -H "Content-Type: application/json" \
  -d '{"role":"admin"}' | jq

curl -s http://localhost:8080/dummyLogin \
  -H "Content-Type: application/json" \
  -d '{"role":"user"}' | jq

DATE_UTC=$(date -u -v+1d +%F)
WEEKDAY_UTC=$(date -u -v+1d +%u)

ROOM_ID=$(curl -s http://localhost:8080/rooms/create \
  -X POST \
  -H "Authorization: Bearer <ADMIN_TOKEN>" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Manual Check Room",
    "description": "room for smoke test",
    "capacity": 6
  }' | jq -r '.room.id')

curl -s "http://localhost:8080/rooms/$ROOM_ID/schedule/create" \
  -X POST \
  -H "Authorization: Bearer <ADMIN_TOKEN>" \
  -H "Content-Type: application/json" \
  -d "{
    \"roomId\": \"$ROOM_ID\",
    \"daysOfWeek\": [$WEEKDAY_UTC],
    \"startTime\": \"09:00\",
    \"endTime\": \"11:00\"
  }" | jq

curl -s "http://localhost:8080/rooms/$ROOM_ID/slots/list?date=$DATE_UTC" \
  -H "Authorization: Bearer <USER_TOKEN>" | jq

SLOT_ID=$(curl -s "http://localhost:8080/rooms/$ROOM_ID/slots/list?date=$DATE_UTC" \
  -H "Authorization: Bearer <USER_TOKEN>" | jq -r '.slots[0].id')

BOOKING_ID=$(curl -s http://localhost:8080/bookings/create \
  -X POST \
  -H "Authorization: Bearer <USER_TOKEN>" \
  -H "Content-Type: application/json" \
  -d "{
    \"slotId\": \"$SLOT_ID\",
    \"createConferenceLink\": true
  }" | jq -r '.booking.id')

curl -s http://localhost:8080/bookings/my \
  -H "Authorization: Bearer <USER_TOKEN>" | jq

curl -s "http://localhost:8080/bookings/list?page=1&pageSize=20" \
  -H "Authorization: Bearer <ADMIN_TOKEN>" | jq

curl -s "http://localhost:8080/bookings/$BOOKING_ID/cancel" \
  -X POST \
  -H "Authorization: Bearer <USER_TOKEN>" \
  -H "Content-Type: application/json" \
  -d '{}' | jq

EMAIL="manual-$(date +%s)@example.com"
PASSWORD="secret123"

curl -s http://localhost:8080/register \
  -X POST \
  -H "Content-Type: application/json" \
  -d "{
    \"email\": \"$EMAIL\",
    \"password\": \"$PASSWORD\",
    \"role\": \"user\"
  }" | jq

curl -s http://localhost:8080/login \
  -X POST \
  -H "Content-Type: application/json" \
  -d "{
    \"email\": \"$EMAIL\",
    \"password\": \"$PASSWORD\"
  }" | jq

GOCACHE=/tmp/go-cache go test ./...
make loadtest
```
