# Разработка на Go

Домашние задания по дисциплине «Разработка на Go».

## Домашнее задание 1. Введение в Go

Программа выводит имя пользователя из переменной окружения, аргументы командной строки и версию Go.

### Запуск

Требуется Go версии 1.24 или выше.

```bash
go version
go run main.go hello 123
```

## Домашнее задание 2. Функции

Два отдельных Go-модуля:

- `gateway` — HTTP-сервер с маршрутом GET /ping.
- `ledger` — хранение и обработка транзакций в памяти.

### Запуск Gateway

Из корня репозитория в первом терминале:

```bash
cd gateway
go run .
```

Проверка из второго терминала (Windows):

```powershell
curl.exe -i http://localhost:8080/ping
```

Ожидается статус `200 OK` и JSON-строка `"pong"`. Также можно открыть http://localhost:8080/ping в браузере.

### Запуск Ledger

Из корня репозитория в отдельном терминале:

```bash
cd ledger
go run .
```

Ledger выводит сообщение о запуске и список сохранённых транзакций. В текущей версии также выполняется проверка бюджетов (ДЗ 3). Хранилище находится в памяти, поэтому после завершения программы данные не сохраняются.

### Проверка функций

Запустить в папках `gateway` и `ledger` отдельно:

```bash
go test ./...
```

Тесты проверяют ответ /ping, добавление и получение транзакций, присвоение ID, обработку нулевой суммы и независимость копии списка от хранилища.

## Домашнее задание 3. Ввод-вывод и обработка ошибок

В Ledger добавлены фиксированные бюджеты по категориям, проверка суммы расходов и загрузка бюджетов из JSON.

Файл `ledger/budgets.json` содержит два бюджета: Food — 5000 руб. и Transport — 2000 руб.

### Запуск

Выполнить из корня репозитория:

```bash
cd ledger
go test ./...
go run .
```

Запускать программу нужно из папки `ledger`, чтобы относительный путь к `budgets.json` был доступен.

Программа загружает бюджеты, добавляет расходы Food на 1200 и 3800 рублей (ровно 5000 рублей), затем отклоняет дополнительный расход Food на 500 рублей с ошибкой `budget exceeded`. Категория Entertainment без бюджета доступна без ограничения. В итоговом списке остаются четыре успешно добавленные транзакции.

`SetBudget` добавляет бюджет или обновляет лимит существующей категории. `LoadBudgets` принимает `io.Reader`, читает JSON и вызывает `SetBudget`. При ошибках чтения и разбора JSON возвращается ошибка, а при превышении лимита транзакция не сохраняется.

Тесты проверяют в том числе точное достижение лимита, превышение лимита, обновление бюджета, категорию без бюджета, загрузку JSON, неправильный JSON и ошибку чтения.

Gateway запускается по инструкции выше.

## Домашнее задание 4. Объектно-ориентированное программирование

В `ledger/core/validation.go` определён интерфейс `Validatable` с методом `Validate() error`, а также методы валидации для Transaction и Budget.

- Transaction: положительная конечная сумма и непустая категория.
- Budget: положительный конечный лимит и непустая категория.
- Дата остаётся строкой без обязательной проверки формата.
- `AddTransaction` и `SetBudget` проверяют данные до изменения хранилища и возвращают ошибку при некорректных значениях.
- `LoadBudgets` проверяет весь список бюджетов до сохранения, чтобы ошибочный объект не привёл к частичному обновлению.
- `CheckValid` принимает любой объект с методом Validate и позволяет одинаково проверять транзакции и бюджеты.

### Запуск

Из корня репозитория:

```bash
cd ledger
go test ./...
go run .
```

В начале программа демонстрирует успешную и неуспешную валидацию обоих типов через интерфейс. Затем выполняется прежняя проверка бюджетов: расходы в пределах лимита сохраняются, а превышающий лимит расход Food на 500 рублей отклоняется.

Тесты проверяют валидацию обоих типов, отказ в сохранении некорректных данных и сохранение логики предыдущих заданий.

## Домашнее задание 5. Разработка веб-приложений

Gateway предоставляет REST API и импортирует бизнес-логику из пакета `ledger/core`. В `gateway/go.mod` используется локальный replace на модуль ledger. В версии ДЗ 5 данные хранились в памяти. Начиная с ДЗ 7 для запуска Gateway необходимы PostgreSQL и Redis (инструкция ниже). Для автоматических тестов оставлено хранилище в памяти.

### Запуск

В первом терминале из корня репозитория:

```bash
cd gateway
go test ./...
go run .
```

Gateway доступен на http://localhost:8080.

### Эндпоинты

| Метод | Путь | Результат |
| --- | --- | --- |
| GET | /ping | 200, JSON-строка "pong" |
| POST | /api/transactions | 201, созданная транзакция с ID |
| GET | /api/transactions | 200, массив транзакций |
| POST | /api/budgets | 201, созданный или обновлённый бюджет |
| GET | /api/budgets | 200, массив бюджетов |

Все ответы имеют Content-Type: application/json; charset=utf-8. Ошибки имеют вид {"error":"описание"}. Неверный JSON и валидация — 400, превышение бюджета — 409, неожиданные ошибки — 500. Неизвестный путь — 404, неподдерживаемый метод — 405.

### Примеры проверки (Windows CMD, второй терминал)

```cmd
curl.exe -i http://localhost:8080/api/transactions
curl.exe -i -X POST http://localhost:8080/api/budgets -H "Content-Type: application/json" -d "{\"category\":\"Food\",\"limit\":1000}"
curl.exe -i http://localhost:8080/api/budgets
curl.exe -i -X POST http://localhost:8080/api/transactions -H "Content-Type: application/json" -d "{\"amount\":700,\"category\":\"Food\",\"description\":\"Lunch\",\"date\":\"2026-12-22\"}"
curl.exe -i -X POST http://localhost:8080/api/transactions -H "Content-Type: application/json" -d "{\"amount\":400,\"category\":\"Food\"}"
curl.exe -i -X POST http://localhost:8080/api/transactions -H "Content-Type: application/json" -d "{\"amount\":-10,\"category\":\"Food\"}"
curl.exe -i http://localhost:8080/api/transactions
```

Второй расход Food отклоняется с 409 (700 + 400 > 1000), отрицательная сумма — с 400, а GET возвращает только одну сохранённую транзакцию. Middleware записывает метод, путь и длительность каждого запроса в консоль Gateway.

Бизнес-логика перенесена в импортируемый пакет, поскольку Go не позволяет импортировать package main. Хранилище теперь представлено структурой Store; операции защищены mutex, поскольку HTTP-запросы могут выполняться одновременно. AddTransaction возвращает созданную транзакцию с назначенным ID и ошибку. Тесты Ledger сохранены в пакете core; запустить их можно из папки ledger командой `go test ./...`.

## Домашнее задание 6. Тестирование

Unit-тесты размещены в `ledger/core/ledger_test.go`, `validation_test.go` и `budget_test.go`. Отдельные таблицы тестов проверяют Transaction.Validate и Budget.Validate, включая нулевые и отрицательные значения, пустую категорию. Для независимых проверок используются `t.Run` и `t.Parallel`.

`Store.Reset()` очищает транзакции и бюджеты. Каждый сценарий использует собственное хранилище и регистрирует его очистку через `t.Cleanup`. Проверяется накопительный лимит бюджета и отсутствие отклонённой транзакции в списке.

Интеграционные тесты в `gateway/internal/api/handlers_test.go` используют `httptest.NewRequest` и `httptest.NewRecorder` с реальным роутером и Ledger. Проверяются ответы 200, 201, 400, 409, 404, 405 и 500, JSON и Content-Type. Для 500 используется подмена хранилища, возвращающая внутреннюю ошибку.

### Запуск тестов и покрытие

Из корня репозитория:

```bash
cd ledger
go test ./... -v -cover -coverprofile=cover.out
go tool cover -func=cover.out
go tool cover -html=cover.out -o cover.html

cd ../gateway
go test ./... -v -cover -coverprofile=cover.out
go tool cover -func=cover.out
go tool cover -html=cover.out -o cover.html
```

Отчёты cover.out и cover.html создаются отдельно в папках ledger и gateway. HTML-отчёт можно открыть в браузере.

### Результаты покрытия

Тесты успешно выполнены 22.12.2026 на Windows (Go 1.27.5). Отчёты cover.out и cover.html сформированы для обоих модулей.

| Модуль | Покрытие основного пакета логики | Общее покрытие модуля |
| --- | ---: | ---: |
| Ledger (`ledger/core`) | 98,4% | 71,6% |
| Gateway (`gateway/internal/api`) | 98,8% | 95,2% |

Общее покрытие получено командой `go tool cover -func=cover.out` (строка total). Оно ниже покрытия основной логики, поскольку входные точки main.go не покрываются автоматическими тестами напрямую (0%). Все unit- и HTTP-интеграционные тесты пройдены.

## Домашнее задание 7. Базы данных

Ledger теперь хранит расходы и бюджеты в PostgreSQL. Миграции Goose находятся в `ledger/migrations`. Установка бюджета выполняется UPSERT, при добавлении расхода проверяется накопленная сумма и лимит внутри транзакции с блокировкой строки бюджета. Для категории без бюджета ограничение не применяется. Суммы проверяются на соответствие NUMERIC(14,2), при отсутствующей дате расхода используется текущая дата.

Пул PostgreSQL: максимум 10 открытых и 5 простаивающих соединений. Redis кеширует результаты отчёта на 30 секунд. Для старых тестов используется отдельное хранилище в памяти; проценты покрытия из раздела ДЗ 6 относятся к версии проекта до внедрения БД.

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

Подробные инструкции также есть в `ledger/README.md` и `gateway/README.md`.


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
