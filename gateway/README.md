# Gateway — ДЗ 7

**Актуальный запуск в ДЗ 12 описан в конце этого файла и в корневом README.** Ранние инструкции описывают предыдущие этапы.

Gateway использует импортируемую бизнес-логику Ledger из `ledger/core`. Существующие HTTP-контракты сохраняются. Добавлен GET /api/reports/summary?from=YYYY-MM-DD&to=YYYY-MM-DD.

## Подготовка PostgreSQL и Redis (Windows CMD)

Из корня репозитория запустить Docker Desktop и выполнить:

```cmd
docker compose up -d --wait db redis
set "DATABASE_URL=postgres://postgres:postgres@localhost:55432/cashapp?sslmode=disable"
set "REDIS_ADDR=localhost:6379"
set "REDIS_DB=0"
set "REDIS_PASSWORD="
go install github.com/pressly/goose/v3/cmd/goose@latest
"%USERPROFILE%\go\bin\goose.exe" -dir ledger/migrations postgres "%DATABASE_URL%" up
```

Если GOPATH отличается от стандартного, путь к goose.exe можно узнать через `go env GOPATH`. Миграции должны применяться до запуска приложения. Команда отката последней миграции:

```cmd
"%USERPROFILE%\go\bin\goose.exe" -dir ledger/migrations postgres "%DATABASE_URL%" down
```

Для отката обеих миграций используется `down-to 0`. Откат удаляет таблицы и их данные, поэтому его следует выполнять только на тестовой БД при необходимости. Оба SQL-файла содержат стандартные секции Goose Up и Down.

Если DATABASE_URL отсутствует, Ledger читает DB_HOST, DB_PORT, DB_USER, DB_PASS и DB_NAME (по умолчанию localhost, 55432, postgres, postgres, cashapp); SSL отключён только для локального подключения. Redis использует REDIS_ADDR, REDIS_DB и REDIS_PASSWORD. Указанные пароли предназначены только для локальной учебной среды.

PostgreSQL доступен с хоста на порту 55432 (порт контейнера 5432). PostgreSQL сохраняет данные в Docker volume `postgres_data`. Redis хранит кеш отчётов 30 секунд.

## Запуск

В той же консоли из корня репозитория:

```cmd
cd ledger
go mod tidy
go test ./...
go run .
cd ..\gateway
go mod tidy
go test ./...
go run .
```

Ledger подключается к PostgreSQL и Redis, выводит количество сохранённых бюджетов и транзакций и завершает консольную проверку. Gateway, как в ДЗ 5, импортирует пакет Ledger и открывает свои подключения к тем же PostgreSQL и Redis, поэтому не требует запущенного отдельного RPC-сервера. В консоли Gateway должны быть сообщения PostgreSQL connected, Redis connected и Gateway service started on port 8080. Второй терминал используется для запросов.

## Проверка API (Windows CMD)

Сначала необходимо установить бюджет на 1000 рублей. Команды рассчитаны на пустую БД.

```cmd
curl.exe -i -X POST http://localhost:8080/api/budgets -H "Content-Type: application/json" -d "{\"category\":\"Food\",\"limit\":1000}"
curl.exe -i -X POST http://localhost:8080/api/transactions -H "Content-Type: application/json" -d "{\"amount\":700,\"category\":\"Food\",\"description\":\"Lunch\",\"date\":\"2026-12-22\"}"
curl.exe -i -X POST http://localhost:8080/api/transactions -H "Content-Type: application/json" -d "{\"amount\":400,\"category\":\"Food\",\"date\":\"2026-12-22\"}"
curl.exe -i http://localhost:8080/api/budgets
curl.exe -i http://localhost:8080/api/transactions
curl.exe -i "http://localhost:8080/api/reports/summary?from=2026-12-01&to=2026-12-31"
curl.exe -i "http://localhost:8080/api/reports/summary?from=2026-12-01&to=2026-12-31"
```

Ожидается 201 для бюджета и первого расхода, 409 для второго расхода и 200 для GET-запросов. Отчёт возвращает from, to, total и categories (агрегация расходов по категориям). Первый запрос на новый интервал выводит в журнал Gateway `report cache miss`, повторный в течение 30 секунд — `report cache hit`. Redis может вернуть результат, вычисленный до последней записи, на протяжении TTL.

Проверка содержимого таблиц из корня репозитория:

```cmd
docker compose exec db psql -U postgres -d cashapp -c "SELECT * FROM budgets;"
docker compose exec db psql -U postgres -d cashapp -c "SELECT * FROM expenses;"
docker compose exec redis redis-cli TTL report:summary:2026-12-01:2026-12-31
```

После завершения Gateway (Ctrl+C) можно повторно запустить Ledger и Gateway, не удаляя Docker volume. GET-запросы должны вернуть уже сохранённые данные. Для остановки контейнеров используйте `docker compose stop`; не удаляйте volume, если нужно сохранить БД.



> Описание реализации и покрытия ДЗ 1–7 выше относится к соответствующим предыдущим версиям проекта. Актуальная архитектура описана ниже.

## Домашнее задание 8. Архитектура и дизайн приложений

Ledger разделён на следующие пакеты:

| Пакет | Назначение |
| --- | --- |
| `ledger/domain` | Сущности, валидация, ошибки и интерфейсы репозиториев и кеша |
| `ledger/internal/repository/pg` | Реализации репозиториев PostgreSQL, SQL-запросы и транзакции |
| `ledger/internal/repository/memory` | Репозиторий в памяти для тестов |
| `ledger/internal/cache` | Реализация кеша Redis |
| `ledger/service` | Интерфейс Service и бизнес-правила, включая проверку бюджета, агрегацию и кеширование отчётов |
| `ledger/app` | Фабрика, конфигурация из env, открытие подключений и сборка зависимостей |

Пакеты domain, service и app открыты для Gateway, так как он находится в отдельном Go-модуле; реализация хранения расположена в internal и не импортируется Gateway.

Gateway получает сервис вызовом `app.New(context.Background())`, проверяет ошибку, вызывает `defer closeFn()` и передаёт интерфейс Service в конструктор HTTP-обработчиков. Валидация выполняется сервисом, Gateway только преобразует DTO и сопоставляет доменные ошибки с кодами 400, 409 и 500.

Репозитории PostgreSQL ничего не знают о правилах бюджета: сервис запрашивает бюджет, подсчитывает уже потраченные копейки и принимает решение о вставке. Операции выполняются через доменный интерфейс CategoryTransaction. PostgreSQL-реализация обеспечивает транзакцию и блокировку категории, чтобы параллельные расходы не превысили лимит. Redis остаётся кешем отчётов с TTL 30 секунд.

Миграции и настройки запуска остаются прежними. Фабрика не запускает миграции. Запуск тестов из корня:

```cmd
cd ledger
go test ./...
cd ..\gateway
go test ./...
go run .
```

Unit-тесты домена, бизнес-логики и HTTP-тесты работают без PostgreSQL и Redis. Для них фабрика `app.NewMemory()` возвращает сервис с тестовым репозиторием и функцией очистки. Для ручной проверки используется работающий Docker Compose из ДЗ 7. Все прежние эндпоинты и форматы JSON сохранены.

## ДЗ 9: таймауты запросов

Middleware устанавливает контекст с таймаутом для всех маршрутов и передаёт его сервису Ledger. По умолчанию REQUEST_TIMEOUT=2s. При отмене или дедлайне возвращается HTTP 504 и JSON {"error":"request timeout"}; частичный ответ не отправляется.

```cmd
curl.exe -i "http://localhost:8080/api/reports/summary?from=2026-12-01&to=2026-12-31"
```

Проверка таймаута (в отчётном периоде должны быть расходы):

```cmd
set "REQUEST_TIMEOUT=600ms"
set "REPORT_TEST_DELAY=2s"
go run .
```

Повторите запрос из другого терминала, ожидается 504 и прекращение heartbeat в логе. Остановите сервер Ctrl+C, очистите переменные и запустите повторно:

```cmd
set "REQUEST_TIMEOUT="
set "REPORT_TEST_DELAY="
go run .
```

Формат успешного отчёта не изменён: from, to, total и массив categories. Тесты запускаются командой `go test ./...`.

## ДЗ 10: пакетный импорт транзакций

`POST /api/transactions/bulk?workers=4` принимает массив объектов с полями amount, category, description, date. workers — число воркеров от 1 до 32 (по умолчанию 4).

```cmd
curl.exe -i -X POST http://localhost:8080/api/budgets -H "Content-Type: application/json" -d "{\"category\":\"BulkDemo10\",\"limit\":1000}"

curl.exe -i -X POST "http://localhost:8080/api/transactions/bulk?workers=4" -H "Content-Type: application/json" -d "[{\"amount\":700,\"category\":\"BulkDemo10\",\"description\":\"Lunch\",\"date\":\"2026-12-22\"},{\"amount\":-10,\"category\":\"BulkDemo10\"},{\"amount\":1200,\"category\":\"BulkDemo10\"},{\"amount\":100,\"category\":\"BulkOther10\",\"date\":\"2026-12-22\"}]"
```

Пример ответа при первом запуске с чистой категорией BulkDemo10 (200 OK):

```json
{
  "accepted": 2,
  "rejected": 2,
  "errors": [
    {"index": 1, "error": "transaction amount must be positive and finite"},
    {"index": 2, "error": "budget exceeded"}
  ]
}
```

Проверить сохранённые транзакции:

```cmd
curl.exe -i http://localhost:8080/api/transactions
```

Завершённый импорт возвращает 200 даже при отдельных отказах; некорректные JSON или workers — 400. Индексы ошибок начинаются с нуля. При отмене — 504 с JSON {"error":"request timeout"}. Записанные перед отменой транзакции не откатываются.

```cmd
go test -race ./...
```

При недоступности C-компилятора см. инструкцию запуска через Docker в корневом README.

## ДЗ 11: Docker

Многоэтапная сборка Gateway использует golang:1.24-alpine и alpine:3.22; финальный образ запускается от непривилегированного пользователя. Из корня репозитория:

```cmd
docker build -t cashapp-gateway:local -f gateway/Dockerfile .
```

Контекст сборки — корень, поскольку Gateway импортирует Ledger через локальный replace. Сначала запустите db и redis, примените миграции Goose (см. корневой README), затем:

```cmd
docker compose up -d --build --wait gateway
docker compose ps
docker compose exec gateway wget -qO- http://127.0.0.1:8080/ping
curl.exe -i http://localhost:8080/ping
```

Внутри сети Gateway обращается к db:5432 и redis:6379; с хоста API доступен на localhost:8080. Для проверки отдельного контейнера docker run и остальных API-ручек см. ДЗ 11 в корневом README. Остановка: docker compose stop.

## ДЗ 12: HTTP -> gRPC

Gateway не подключается к PostgreSQL или Redis. При запуске он открывает gRPC-клиент по LEDGER_ADDR (локально localhost:50051, в Compose ledger:50051), проверяет готовность Ledger и принимает HTTP на GATEWAY_PORT (8080). Контекст HTTP-запроса передаётся каждому RPC, ошибки переводятся в прежний JSON и статусы. GET /ready использует gRPC health, GET /ping — liveness. При SIGTERM выполняется graceful shutdown.

Актуальный запуск, переменные и проверка API описаны в корневом README, раздел ДЗ 12. Сгенерированный пакет находится в gateway/ledger/v1. Для сборки Gateway из корня: docker build -t cashapp-gateway:local -f gateway/Dockerfile .
