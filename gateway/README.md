# Gateway — ДЗ 7

Gateway использует импортируемую бизнес-логику Ledger из `ledger/core`. Существующие HTTP-контракты сохраняются. Добавлен GET /api/reports/summary?from=YYYY-MM-DD&to=YYYY-MM-DD.

## Подготовка PostgreSQL и Redis (Windows CMD)

Из корня репозитория запустить Docker Desktop и выполнить:

```cmd
docker compose up -d --wait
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
docker compose exec postgres psql -U postgres -d cashapp -c "SELECT * FROM budgets;"
docker compose exec postgres psql -U postgres -d cashapp -c "SELECT * FROM expenses;"
docker compose exec redis redis-cli TTL report:summary:2026-12-01:2026-12-31
```

После завершения Gateway (Ctrl+C) можно повторно запустить Ledger и Gateway, не удаляя Docker volume. GET-запросы должны вернуть уже сохранённые данные. Для остановки контейнеров используйте `docker compose stop`; не удаляйте volume, если нужно сохранить БД.

