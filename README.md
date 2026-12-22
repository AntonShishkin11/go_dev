# Разработка на Go

Домашние задания по дисциплине «Разработка на Go».

**Актуальная архитектура и запуск — в разделе [ДЗ 12](#домашнее-задание-12-grpc-и-инфраструктура).** Предыдущие разделы отражают последовательные этапы, поэтому команды запуска Gateway из ДЗ 1–11 относятся к прежней архитектуре.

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

## Домашнее задание 9. Основы многопоточности

При cache miss отчёт получает категории расходов за указанный период из PostgreSQL. Для каждой категории запускается горутина с отдельным SQL-запросом суммы. Все горутины получают один контекст, записывают результаты в разные элементы срезов и объединяют их после `sync.WaitGroup.Wait()`. При отмене или ошибке вычисления прекращаются, частичный отчёт не сохраняется. Heartbeat с `time.Ticker` пишет сообщение раз в 400 мс и завершается вместе с расчётом.

Эндпоинт:

```cmd
curl.exe -i "http://localhost:8080/api/reports/summary?from=2026-12-01&to=2026-12-31"
```

Пример ответа 200 OK:

```json
{"from":"2026-12-01","to":"2026-12-31","total":1400,"categories":[{"category":"Food","amount":700},{"category":"Study","amount":700}]}
```

Некорректный диапазон дат даёт 400. JSON-контракт отчёта сохранён из предыдущего задания.

### Таймауты запросов

На все маршруты Gateway распространяется middleware с `context.WithTimeout`. По умолчанию таймаут — 2 секунды, меняется переменной `REQUEST_TIMEOUT` (формат Go duration, например `600ms` или `2s`). Контекст передаётся по всей цепочке до SQL и Redis. После завершения отменённого обработчика middleware отправляет 504 Gateway Timeout с JSON:

```json
{"error":"request timeout"}
```

Для воспроизводимой проверки отмены даже на маленькой БД используется необязательная переменная `REPORT_TEST_DELAY` (по умолчанию `0s`). При положительной задержке кеш отчётов обходится, а каждая рабочая горутина ждёт указанное время с возможностью досрочной отмены через `ctx.Done()`.

Проверка из папки gateway в Windows CMD (PostgreSQL и Redis должны быть запущены; в периоде отчёта нужна хотя бы одна транзакция):

```cmd
set "REQUEST_TIMEOUT=600ms"
set "REPORT_TEST_DELAY=2s"
go run .
```

В другом окне выполните приведённый выше curl. Ожидается 504, в логе — `report calculation in progress`, `report heartbeat stopped`, `report calculation canceled: context deadline exceeded`. Остановите Gateway (Ctrl+C), очистите переменные и запустите снова:

```cmd
set "REQUEST_TIMEOUT="
set "REPORT_TEST_DELAY="
go run .
```

Обычный запрос вновь возвращает 200, Redis работает с TTL 30 секунд. Тесты обоих модулей запускаются через `go test ./...` из ledger и gateway. Добавлены проверки параллельного запуска рабочих горутин, их завершения при отмене, таймаута отчёта и формата ответа 504.

## Домашнее задание 10. Синхронизация и каналы

### Пакетный импорт

`POST /api/transactions/bulk?workers=4` принимает JSON-массив транзакций в том же формате, что и одиночный POST /api/transactions. Параметр workers необязательный: по умолчанию 4, допустимы целые числа от 1 до 32. Индексы ошибок начинаются с 0 и соответствуют исходному массиву.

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

Пустой массив возвращает 200 с `{"accepted":0,"rejected":0,"errors":[]}`. Неверный JSON, тело не в виде массива или некорректный workers дают 400. Ошибки отдельных транзакций не отменяют импорт остальных: завершённый импорт возвращает 200, включая случай, когда часть или все элементы отклонены.

### Организация конкурентной обработки

В `ledger/service/bulk.go` создаются каналы jobs и results. N воркеров читают задания, вызывают существующий AddTransaction с контекстом запроса и передают результат вместе с индексом. Счётчики accepted/rejected защищены atomic.Int64; только коллектор пополняет срез ошибок и после получения всех результатов сортирует его по индексам. Канал jobs закрывается после отправки заданий (или отмены); после WaitGroup.Wait() закрывается results. Коллектор передаёт итог сервису.

При записи применяется прежняя проверка бюджета: PostgreSQL-транзакция и блокировка на категорию не позволяют конкурентным операциям превысить бюджет. Порядок принятия транзакций в одной категории при нескольких воркерах не гарантируется. Если лимита не хватает на все операции, он расходуется в порядке получения блокировки.

При отмене контекста воркеры перестают брать новые задания, прерывают операции БД через контекст и завершаются. Сервис возвращает частичную сводку обработанных элементов и ошибку контекста. Gateway использует таймаут ДЗ 9 и возвращает 504 с `{"error":"request timeout"}`. Принятые до отмены транзакции остаются в БД: пакетный импорт не является одной общей транзакцией. Повторный запрос может создать новые записи; идемпотентность не предусмотрена.

### Тестирование с детектором гонок

Из корня репозитория в Windows CMD:

```cmd
cd ledger
go test -race ./...
cd ..\gateway
go test -race ./...
```

Проверяются смешанные результаты, конкуренция за один бюджет, реальная параллельность старта воркеров, частичная сводка при отмене, корректное завершение, HTTP 200/400/504 и формат JSON. Для -race необходим доступный C-компилятор (CGO_ENABLED=1). Если на Windows он не установлен, можно использовать Docker Desktop и официальный образ Go. Из корня репозитория:

```cmd
docker run --rm -v "%CD%:/src" -w /src/ledger golang:1.24 go test -race ./...
docker run --rm -v "%CD%:/src" -w /src/gateway golang:1.24 go test -race ./...
```

## Домашнее задание 11. Docker и инфраструктура

Gateway и Ledger получили двухэтапные Dockerfile. Builder использует `golang:1.24-alpine`, сначала скачивает зависимости, затем собирает бинарный файл с `CGO_ENABLED=0`, `-trimpath`, `-ldflags="-s -w"`. Runner на `alpine:3.22` содержит только бинарник, минимальный набор системных пакетов и непривилегированного пользователя. Ledger пока остаётся библиотекой внутри Gateway: его самостоятельный образ собирается, но не запускается в Compose.

В Compose три сервиса: db (PostgreSQL 16), redis и gateway. PostgreSQL использует прежний volume postgres_data и порт 55432 снаружи, Redis — порт 6379. Внутри Docker-сети адреса сервисов: db:5432, redis:6379 и gateway:8080. Gateway опубликован на localhost:8080. Он запускается после успешных healthcheck обоих зависимых сервисов; собственный healthcheck проверяет /ping через wget.

### 1. Запуск инфраструктуры и миграции

Все команды ниже выполняются из корня репозитория в Windows CMD. При переходе с ДЗ 10 остановите Gateway, запущенный через go run (Ctrl+C). Старый Compose-сервис postgres переименован в db. Один раз остановите прежние контейнеры, включая устаревшие, **не удаляя volume**:

```cmd
docker compose down --remove-orphans
docker compose up -d --wait db redis
docker compose ps
```

Примените миграции Goose после готовности PostgreSQL, до запуска Gateway:

```cmd
set "DATABASE_URL=postgres://postgres:postgres@localhost:55432/cashapp?sslmode=disable"
"%USERPROFILE%\go\bin\goose.exe" -dir ledger/migrations postgres "%DATABASE_URL%" up
```

Если Goose ещё не установлен: `go install github.com/pressly/goose/v3/cmd/goose@latest`. Миграции уже применённой БД повторно не выполняются. Не используйте `docker compose down -v`, если необходимо сохранить данные.

### 2. Сборка обоих образов

```cmd
docker build -t cashapp-ledger:local -f ledger/Dockerfile ./ledger
docker build -t cashapp-gateway:local -f gateway/Dockerfile .
docker image ls cashapp-ledger
docker image ls cashapp-gateway
```

У Gateway контекст сборки — корень репозитория, а не только gateway/, потому что gateway/go.mod содержит локальный replace на ../ledger. Dockerfile расположен именно в gateway/Dockerfile. У Ledger контекст — ./ledger.

### 3. Проверка отдельного Docker-контейнера (без Compose Gateway)

Контейнеры db и redis должны работать. Для каталога go_dev Compose создаёт сеть go_dev_default. Если каталог называется иначе, имя сети можно уточнить командой docker network ls.

```cmd
docker run --rm -d --name cashapp-gateway-test --network go_dev_default -p 127.0.0.1:8080:8080 -e "DATABASE_URL=postgres://postgres:postgres@db:5432/cashapp?sslmode=disable" -e "REDIS_ADDR=redis:6379" cashapp-gateway:local
docker logs cashapp-gateway-test
curl.exe -i http://localhost:8080/ping
docker stop cashapp-gateway-test
```

Ожидается HTTP 200 и JSON-строка "pong". Остановите отдельный контейнер до запуска Compose Gateway, иначе порт 8080 будет занят.

### 4. Запуск Gateway через Compose

```cmd
docker compose up -d --build --wait gateway
docker compose ps
docker compose logs gateway
docker compose exec gateway wget -qO- http://127.0.0.1:8080/ping
curl.exe -i http://localhost:8080/ping
```

Все три контейнера должны стать healthy. Для тестирования API можно использовать приложение, как и в предыдущих заданиях.

### 5. Быстрая проверка API

Пример с новой категорией DockerDemo11:

```cmd
curl.exe -i -X POST http://localhost:8080/api/budgets -H "Content-Type: application/json" -d "{\"category\":\"DockerDemo11\",\"limit\":1000}"
curl.exe -i http://localhost:8080/api/budgets
curl.exe -i -X POST http://localhost:8080/api/transactions -H "Content-Type: application/json" -d "{\"amount\":300,\"category\":\"DockerDemo11\",\"description\":\"Docker test\",\"date\":\"2026-12-22\"}"
curl.exe -i http://localhost:8080/api/transactions
curl.exe -i "http://localhost:8080/api/reports/summary?from=2026-12-01&to=2026-12-31"
curl.exe -i -X POST "http://localhost:8080/api/transactions/bulk?workers=4" -H "Content-Type: application/json" -d "[{\"amount\":100,\"category\":\"DockerDemo11\",\"date\":\"2026-12-22\"},{\"amount\":-1,\"category\":\"DockerDemo11\"},{\"amount\":2000,\"category\":\"DockerDemo11\"}]"
```

Ожидаются 201 на одиночных POST, 200 на GET и 200 с accepted=1, rejected=2 на bulk при первом запуске с чистой категорией. Отчёт зависит от сохранённых данных; кеш Redis действует до 30 секунд.

### 6. Переменные окружения и остановка

| Переменная | Значение в Compose |
| --- | --- |
| DATABASE_URL | postgres://postgres:postgres@db:5432/cashapp?sslmode=disable |
| REDIS_ADDR | redis:6379 |
| REDIS_DB | 0 |
| REDIS_PASSWORD | пустая строка |
| REQUEST_TIMEOUT | 2s по умолчанию |
| REPORT_TEST_DELAY | 0s по умолчанию |
| POSTGRES_USER / POSTGRES_PASSWORD / POSTGRES_DB | postgres / postgres / cashapp |

Учебные учётные данные не предназначены для production. Для подключения с хоста используется localhost:55432, а из контейнера — db:5432. Если требуется сменить таймаут для ДЗ 9, переменные REQUEST_TIMEOUT и REPORT_TEST_DELAY передаются в Compose из окружения при пересоздании контейнера.

```cmd
docker compose stop
```

Повторный запуск после остановки: `docker compose up -d --wait db redis`, затем при актуальной схеме `docker compose up -d --wait gateway`. Удалить контейнеры и сеть, оставив данные PostgreSQL: `docker compose down`.

## Домашнее задание 12. gRPC и инфраструктура

Gateway и Ledger работают как отдельные процессы. Gateway принимает HTTP на :8080 и передаёт все операции в Ledger через gRPC; Ledger выполняет существующую бизнес-логику и единственный обращается к PostgreSQL и Redis. Домен, сервис, транзакционная блокировка бюджета, конкурентный отчёт и worker pool остаются без изменений.

```text
HTTP client -> Gateway :8080 -> gRPC Ledger :50051 -> PostgreSQL
                                             |
                                             +----> Redis
```

Контракт `proto/ledger/v1/ledger.proto` содержит шесть RPC: AddTransaction, ListTransactions, SetBudget, ListBudgets, GetReportSummary, ImportTransactions. Отчёт сохраняет поля from, to, total и categories (а не только map); bulk включает индексы ошибок. Сгенерированные пакеты расположены в ledger/ledger/v1 и gateway/ledger/v1; по сети они используют одинаковый protobuf-контракт. Gateway использует только доменные типы как DTO для совместимости с предыдущими тестами, но не вызывает бизнес-сервис и не открывает БД или Redis.

Ошибки: InvalidArgument -> 400, FailedPrecondition/Aborted -> 409, DeadlineExceeded/Canceled -> 504, остальные -> 500. Успешные HTTP-контракты не изменились. Частичный bulk возвращает 200; при отмене уже сохранённые записи не откатываются.

### Конфигурация

Скопируйте .env.example в .env (он игнорируется Git). Compose читает его автоматически. Указанные значения предназначены для локальной учебной среды.

| Переменная | Значение по умолчанию | Назначение |
| --- | --- | --- |
| DATABASE_URL | postgres://postgres:postgres@localhost:55432/cashapp?sslmode=disable | Goose с хоста |
| LEDGER_DATABASE_URL | postgres://postgres:postgres@db:5432/cashapp?sslmode=disable | DSN для Ledger внутри Compose |
| POSTGRES_USER / POSTGRES_PASSWORD / POSTGRES_DB | postgres / postgres / cashapp | PostgreSQL |
| DB_HOST_PORT | 55432 | Порт БД на хосте |
| LEDGER_REDIS_ADDR | redis:6379 | Redis внутри Compose |
| REDIS_HOST_PORT / REDIS_DB / REDIS_PASSWORD | 6379 / 0 / пусто | Redis |
| LEDGER_PORT | 50051 | Порт gRPC Ledger |
| LEDGER_ADDR | ledger:50051 | Адрес Ledger у Gateway |
| LEDGER_CONNECT_TIMEOUT | 15s | Таймаут установления соединения при старте Gateway |
| GATEWAY_PORT / GATEWAY_HOST_PORT | 8080 / 8080 | Внутренний и внешний HTTP-порты |
| GATEWAY_BIND | 127.0.0.1 | Интерфейс публикации HTTP |
| REQUEST_TIMEOUT | 2s | Таймаут каждого HTTP-запроса, передаётся по gRPC |
| REPORT_TEST_DELAY | 0s | Дополнительная задержка только для проверки таймаута отчёта |

Ledger в контейнере получает DATABASE_URL и REDIS_ADDR из LEDGER_DATABASE_URL и LEDGER_REDIS_ADDR, чтобы хостовые localhost-адреса случайно не использовались внутри сети Docker. При изменении портов или учётных данных согласуйте DSN и адреса. PostgreSQL-том сохранён из ДЗ 11; смена переменных POSTGRES_* сама по себе не меняет параметры существующей базы.

### Запуск с Makefile (Linux / POSIX shell)

Для make migrate-up нужен установленный Goose; для make build/test — Go 1.24+. Генерировать protobuf при каждом запуске не нужно, файлы уже в Git.

```bash
cp .env.example .env
make migrate-up
make compose-up
make logs
```

make migrate-up запускает БД, ждёт healthcheck и применяет миграции. make compose-up также зависит от migrate-up, поэтому после подготовки .env можно сразу выполнить make compose-up. make compose-down останавливает стенд без удаления volume. Дополнительные цели: make build (два бинарника в bin/), make test, make proto, make migrate-down (откат последней миграции).

### Запуск в Windows CMD без Makefile

Из корня репозитория. При переходе с предыдущей версии остановите старые контейнеры, не удаляя данные:

```cmd
docker compose down
copy .env.example .env
docker compose up -d --wait db redis
set "DATABASE_URL=postgres://postgres:postgres@localhost:55432/cashapp?sslmode=disable"
"%USERPROFILE%\go\bin\goose.exe" -dir ledger/migrations postgres "%DATABASE_URL%" up
docker compose up -d --build --wait ledger
docker compose up -d --build --wait gateway
docker compose ps
docker compose logs ledger gateway
```

Goose должен выполнить миграции до старта Ledger. Ожидаемые логи: Ledger gRPC service listening on :50051 и Connected to Ledger at ledger:50051. Все четыре сервиса (включая Redis) становятся healthy.

Проверка:

```cmd
curl.exe -i http://localhost:8080/ping
curl.exe -i http://localhost:8080/ready
curl.exe -i -X POST http://localhost:8080/api/budgets -H "Content-Type: application/json" -d "{\"category\":\"GrpcDemo12\",\"limit\":1000}"
curl.exe -i http://localhost:8080/api/budgets
curl.exe -i -X POST http://localhost:8080/api/transactions -H "Content-Type: application/json" -d "{\"amount\":700,\"category\":\"GrpcDemo12\",\"date\":\"2026-12-22\"}"
curl.exe -i -X POST http://localhost:8080/api/transactions -H "Content-Type: application/json" -d "{\"amount\":400,\"category\":\"GrpcDemo12\"}"
curl.exe -i -X POST http://localhost:8080/api/transactions -H "Content-Type: application/json" -d "{\"amount\":-10,\"category\":\"GrpcDemo12\"}"
curl.exe -i http://localhost:8080/api/transactions
curl.exe -i "http://localhost:8080/api/reports/summary?from=2026-12-01&to=2026-12-31"
curl.exe -i -X POST "http://localhost:8080/api/transactions/bulk?workers=4" -H "Content-Type: application/json" -d "[{\"amount\":100,\"category\":\"GrpcDemo12\",\"date\":\"2026-12-22\"},{\"amount\":-1,\"category\":\"GrpcDemo12\"},{\"amount\":2000,\"category\":\"GrpcDemo12\"}]"
docker compose logs ledger
```

При первом прогоне для новой категории ожидаются 201 на валидных одиночных POST, 409 при превышении бюджета, 400 при невалидной транзакции, 200 для чтения и отчёта, 200 с accepted=1/rejected=2 для bulk. В логах Ledger видны имена RPC.

### Readiness, таймауты и завершение

/ping остаётся liveness-проверкой с ответом "pong". /ready проверяет стандартный gRPC Health.Check Ledger (200 с {"status":"ready"}, 503 если Ledger недоступен при работающем Gateway; при общем таймауте действует прежний 504). Ledger проверяет схему базы и соединения при старте и выставляет SERVING только после успешной инициализации; внутренний healthcheck запускает ledger healthcheck. Gateway зависит от готового Ledger. При SIGINT/SIGTERM HTTP-сервер вызывает Shutdown, Ledger выставляет NOT_SERVING, вызывает GracefulStop и при необходимости Stop после 5 секунд. Соединения закрываются.

Для воспроизведения 504 в Windows CMD при запущенном db и redis задайте задержку прямо в Ledger и короткий таймаут Gateway:

```cmd
set "REPORT_TEST_DELAY=2s"
set "REQUEST_TIMEOUT=600ms"
docker compose up -d --force-recreate --no-deps --wait ledger
docker compose up -d --force-recreate --no-deps --wait gateway
curl.exe -i "http://localhost:8080/api/reports/summary?from=2026-12-01&to=2026-12-31"
docker compose logs ledger gateway
set "REPORT_TEST_DELAY="
set "REQUEST_TIMEOUT="
docker compose up -d --force-recreate --no-deps --wait ledger
docker compose up -d --force-recreate --no-deps --wait gateway
```

В периоде нужна хотя бы одна транзакция. При тестовой задержке отчёт обходит Redis. Ожидается 504, прекращение heartbeat и отмена RPC. Для демонстрации graceful shutdown выполните docker compose stop gateway ledger, затем снова docker compose up -d --wait ledger gateway.

### Генерация protobuf и тестирование

Установите protoc с well-known types и совместимые версии плагинов (версии закреплены для воспроизводимости):

```bash
go install google.golang.org/protobuf/cmd/protoc-gen-go@v1.36.5
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@v1.5.1
export PATH="$(go env GOPATH)/bin:$PATH"
make proto
make test
make build
```

В Makefile для Gateway указан override go_package, поскольку оба модуля имеют свой локальный пакет. Сгенерированные файлы не редактируются вручную. В тестах Ledger реальный gRPC-сервер с in-memory репозиторием проверяется через bufconn; Gateway проверяет HTTP -> gRPC и статусы 400, 409, 504, 500. Старые тесты бизнес-логики и HTTP остаются. В production Gateway не импортирует приложение Ledger; общие структуры и тестовые фабрики по-прежнему используют локальный replace, поэтому контекст сборки Gateway — корень репозитория.

Gateway использует прямое gRPC-соединение без HTTP-прокси. Если Ledger healthy, а Gateway не стартует, проверьте LEDGER_ADDR (ledger:50051 внутри Compose) и диагностический лог Connecting to Ledger. Таймаут старта LEDGER_CONNECT_TIMEOUT не влияет на REQUEST_TIMEOUT для обычных запросов.
