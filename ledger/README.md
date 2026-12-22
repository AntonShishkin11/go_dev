# Ledger — ДЗ 7

**Актуальный запуск в ДЗ 12 описан в конце этого файла и в корневом README.** Ранние инструкции описывают предыдущие этапы.

Ledger хранит бюджеты и транзакции в PostgreSQL, а агрегированные отчёты — в Redis с TTL 30 секунд. Для локальных unit-тестов сохранено отдельное хранилище в памяти.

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

## ДЗ 9: конкурентный отчёт и отмена

`service/report.go` получает список категорий в периоде через `ListCategories(ctx, from, to)`. Для каждой категории запускается отдельная горутина с `SumByCategoryForPeriod(ctx, category, from, to)`. PostgreSQL-запросы используют QueryContext и QueryRowContext, а результаты записываются в отдельные элементы срезов и объединяются после WaitGroup. При ошибке дочерний контекст отменяется. Heartbeat с time.Ticker (400 мс) завершается до возврата метода отчёта. Redis сохраняет готовую сводку с TTL 30 секунд, но не сохраняет отменённый расчёт.

`REPORT_TEST_DELAY` — необязательная тестовая задержка на категорию (по умолчанию 0s). Если она положительная, кеш обходится, а ожидание прерывается по ctx.Done(). Это позволяет воспроизвести таймаут через Gateway. Обычный запуск не использует искусственную задержку.

```cmd
go test ./...
```

Тесты проверяют независимый старт двух вычислений, отмену, ожидание завершения рабочих горутин и отсутствие частичного результата. Порядок ручной проверки приведён в корневом README.

## ДЗ 10: worker pool для импорта

`ImportTransactions(ctx, transactions, workers)` реализован в `service/bulk.go`. Канал jobs содержит индекс и транзакцию; отдельные воркеры вызывают AddTransaction, поэтому сохраняются валидация и атомарная проверка бюджета через PostgreSQL. Результаты отправляются в results. Счётчики accepted/rejected — atomic.Int64; единственный коллектор формирует список ошибок, сортирует его по исходным индексам и возвращает сводку. После закрытия jobs WaitGroup дожидается всех воркеров, затем закрывается results.

При отмене контекста прекращается отправка и приём новых заданий, начатые операции используют контекст запроса. Возвращаются частичная сводка (только начатые и завершившиеся операции) и ошибка контекста. Успешные записи остаются в PostgreSQL.

Запуск тестов:

```cmd
go test -race ./...
```

Проверяются обработка смешанного набора, сохранение лимита при конкурентных операциях, параллельный запуск воркеров, отмена и завершение пула. Пример HTTP-запроса и запуск race-тестов в Docker приведены в корневом README.

## ДЗ 11: Docker

Ledger имеет отдельный multi-stage Dockerfile: сборка Go в builder, лёгкий Alpine runner с бинарником и непривилегированным пользователем. Из корня репозитория:

```cmd
docker build -t cashapp-ledger:local -f ledger/Dockerfile ./ledger
docker image ls cashapp-ledger
```

Ledger пока не запускается отдельным контейнером в Compose: Gateway импортирует его как Go-библиотеку. Самостоятельный бинарник Ledger выводит количество бюджетов и расходов после подключения к PostgreSQL и Redis. Для запуска инфраструктуры и применения миграций см. ДЗ 11 в корневом README. Сервис PostgreSQL теперь называется db, прежний volume postgres_data и порт 55432 сохранены.

## ДЗ 12: gRPC-сервер

Ledger теперь отдельный демон, слушающий 0.0.0.0:50051 (LEDGER_PORT). gRPC-слой internal/grpcapi преобразует сообщения в доменные структуры и вызывает Service. Store, бизнес-правила, Redis cache и конкурентный импорт сохранены. Ошибки переводятся в InvalidArgument, FailedPrecondition, DeadlineExceeded/Canceled или Internal. Стандартный Health/Check используется Gateway и Docker healthcheck. При SIGTERM Ledger завершает RPC и закрывает PostgreSQL/Redis.

Сгенерированный пакет расположен в ledger/ledger/v1. Миграции Goose выполняются до запуска. В Compose Ledger получает DATABASE_URL и REDIS_ADDR для Docker-сети. Полный порядок запуска, конфигурация и make proto описаны в корневом README. Сборка из корня: docker build -t cashapp-ledger:local -f ledger/Dockerfile ./ledger .
