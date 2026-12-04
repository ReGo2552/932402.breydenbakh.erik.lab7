# 932402.breydenbakh.erik.lab7

Лабораторная работа №7 по курсу «Веб-технологии», ТГУ, группа 932402.
Вариант 2: «Товары» (каталог с фильтрацией по цене).

Основная реализация перенесена на Go (`go_server/`) с сохранением исходного варианта на Node.js (`server.js`).

## Возможности

REST API над таблицей `products` (SQLite: `id`, `name`, `price`, `stock`):

- `GET /api/products` - список товаров.
  - `?minPrice=100&maxPrice=500` - фильтрация по диапазону цены (`WHERE price BETWEEN ? AND ?`).
- `POST /api/products` - создать товар. Тело: `{ "name": string, "price": number, "stock": integer }`.
- `PATCH /api/products/:id` - изменить **только** `stock` (лишние поля отклоняются). Тело: `{ "stock": integer }`.
- `DELETE /api/products/:id` - удалить товар.
- `GET /` (в Go-версии) - минимальный веб-интерфейс (HTML/CSS/JS, встроенный через `embed.FS`) для проверки всех маршрутов и просмотра последнего HTTP-ответа.

Валидация: `name` не пустой, `price >= 0` (конечное число, не `NaN`/`Inf`), `stock >= 0` (целое), `id > 0` (целое) - иначе `400`. Обращение к несуществующему `id` (`PATCH`/`DELETE`) возвращает `404`. Все запросы к БД выполняются через параметризованные `?`-плейсхолдеры.

## Структура Go-версии (`go_server/`)

- `cmd/main.go` - запуск HTTP-сервера с таймаутами и graceful shutdown (`SIGINT`/`SIGTERM`).
- `internal/model/model.go` - модели `Product`, `ProductFilter`, DTO запросов/ошибок и `ErrNotFound`.
- `internal/repository/sqlite.go` - работа с SQLite (`database/sql` + `modernc.org/sqlite`), автосоздание таблицы `products`.
- `internal/handler/handler.go` - маршрутизация на `http.NewServeMux`, валидация JSON/query-параметров, middleware логирования (`log/slog`) и перехвата паник.
- `internal/handler/handler_test.go` - тесты HTTP-обработчиков и валидации.
- `web/` - статические файлы тестового интерфейса (`index.html`, `styles.css`, `app.js`, `embed.go`).

## Как запустить

### Go-версия (основная)

```bash
cd go_server
go run ./cmd
```

Сервер запускается на порту `3000` (настраивается через `PORT`), путь к файлу БД задаётся через `DB_PATH` (по умолчанию `app.db`). При первом запуске таблица создаётся автоматически; файлы `*.db` исключены из git (`.gitignore`).

После старта интерфейс для проверки запросов открывается по адресу `http://localhost:3000/`.

### Версия на Node.js (исходная)

```bash
npm install
node server.js
```

## Тесты (`handler_test.go`)

Запуск тестов Go-сервера с детектором гонок:

```bash
cd go_server
go test -v -race ./...
```

В [handler_test.go](go_server/internal/handler/handler_test.go) используется `net/http/httptest` и in-memory SQLite (`:memory:`):

- `TestProductsCRUDAndPriceFilter` - проверяет пустой список (`[]`, не `null`), отдачу HTML на `GET /`, создание товаров (`POST`), фильтрацию `minPrice`/`maxPrice`, обновление только `stock` (`PATCH`), удаление (`DELETE`) и ответы `404` для несуществующих или удалённых записей.
- `TestValidationErrors` - 21 подтест на краевые случаи валидации (`400`): отрицательные, пустые и `NaN`/`Inf` параметры фильтра, `minPrice > maxPrice`, пустое тело `POST`, пробелы в `name`, отсутствие обязательных полей, дробный или отрицательный `stock`, лишние поля в `POST` и `PATCH`, а также некорректный `id`.

## Примеры запросов (`curl`)

```bash
curl -X POST http://localhost:3000/api/products \
  -H "Content-Type: application/json" \
  -d '{"name":"Клавиатура","price":1500,"stock":10}'

curl "http://localhost:3000/api/products?minPrice=1000&maxPrice=2000"

curl -X PATCH http://localhost:3000/api/products/1 \
  -H "Content-Type: application/json" \
  -d '{"stock":5}'

curl -X DELETE http://localhost:3000/api/products/1
```

## Стек

- Go (`net/http`, `database/sql`, `modernc.org/sqlite`, `log/slog`, `embed`), `httptest`.
- Node.js, Express 5, `better-sqlite3` (в `server.js`).
