# Expense Tracker API (Go)

Backend-сервис для учета личных расходов: аккаунт, категории, расходы, JWT-аутентификация, фильтрация расходов по диапазону дат и категории.

## Стек

- Go (`go 1.25`, см. `go.mod`)
- HTTP router: `chi`
- PostgreSQL + `pgx/v5`
- Миграции: `migrate/migrate`
- Валидация: `go-playground/validator`
- Аутентификация: JWT (`HS256`)
- Хеширование паролей: Argon2id

## Возможности

- Регистрация аккаунта и логин
- Получение профиля текущего пользователя
- CRUD категорий расходов
- CRUD расходов
- Фильтрация расходов по `category_uuid`, `from`, `to`, `limit`, `offset`
- Healthcheck: `/monitor/health`
- Graceful shutdown и readiness drain

## Архитектура

Проект организован по слоям:

- `internal/domain` - доменные сущности и инварианты
- `internal/usecase` - бизнес-логика (команды)
- `internal/query` - сценарии чтения
- `internal/repository/postgres` - работа с PostgreSQL
- `internal/transport/httpx` - HTTP handlers, middleware, DTO
- `internal/platform` - инфраструктура (HTTP server, DB)
- `cmd/api` - точка входа приложения

## Быстрый старт

### 1) Требования

- Go
- Docker + Docker Compose
- `make`

### 2) Поднять PostgreSQL

```bash
make up
```

### 3) Применить миграции

```bash
make migrate-up
```

### 4) Запустить API

```bash
make run
```

Сервис по умолчанию стартует на `http://localhost:3000`.

### 5) Остановить инфраструктуру

```bash
make down
```

## Конфигурация

Загрузка конфигурации:

- если задан `CONFIG_PATH` - читается файл по этому пути
- иначе, если есть `.env` в корне - читается `.env`
- иначе - читается из переменных окружения

Обязательные переменные:

- `DB_PASSWORD`
- `SECURITY_JWT_SECRET_KEY`

Пример для локальной разработки находится в `.env`.

Логирование:

- формат логов: JSON (`slog`)
- уровень логирования зависит от `APP_ENV`:
  - `dev` -> `DEBUG`
  - `prod` -> `INFO`
  - `test` -> `WARN`

## Миграции

Основные команды:

```bash
make migrate-create name=add_something
make migrate-up
make migrate-down
```

Тестовая БД:

```bash
make test-migrate-up
make test-migrate-down
make test-db-reset
```

## Тесты

```bash
make test
make test-unit
make test-integration
```

`make test` запускает `go test ./...` с `CONFIG_PATH=test.env`.

## Smoke script

Полный happy-path API можно проверить одним запуском:

```bash
./scripts/smoke.sh
```

Зависимости:

- `curl`
- `jq`
- Запущенный API (`BASE_URL`, по умолчанию `http://localhost:3000`)
- Доступная PostgreSQL с применёнными миграциями

Рекомендуемый порядок перед запуском smoke:

```bash
make up
make migrate-up
make run
```

Либо одной командой через `make`:

```bash
make smoke
```

`make smoke` автоматически:

- поднимает БД (`make up`)
- применяет миграции (`make migrate-up`)
- запускает API в фоне
- ждёт `/monitor/health`
- запускает `./scripts/smoke.sh`
- завершает фоновый API после smoke (освобождает порт `3000`)

Скрипт выполняет:

- `POST /account/`
- `POST /login`
- `POST /category/`
- `POST /expense/`
- `POST /expense/filter`

Настраиваемые переменные окружения:

- `BASE_URL` (по умолчанию `http://localhost:3000`)
- `TODAY` (по умолчанию текущая UTC-дата, формат `YYYY-MM-DD`)
- `EMAIL`, `PASSWORD`, `FIRST_NAME`, `LAST_NAME`
- `CATEGORY_NAME`, `EXPENSE_NAME`, `EXPENSE_AMOUNT`

## API

Все успешные ответы возвращаются в envelope:

```json
{
  "data": {}
}
```

Ошибки:

```json
{
  "error": {
    "code": "bad_request",
    "message": "validation error",
    "details": []
  }
}
```

### Публичные endpoint'ы

- `GET /monitor/health`
- `POST /login`
- `POST /account/`

### Endpoint'ы с Bearer токеном

- `GET /account/`
- `POST /category/`
- `PATCH /category/{categoryUuid}`
- `GET /category/`
- `GET /category/{categoryUuid}`
- `DELETE /category/{categoryUuid}`
- `POST /expense/`
- `PATCH /expense/{expenseUuid}`
- `POST /expense/filter`
- `GET /expense/{expenseUuid}`
- `DELETE /expense/{expenseUuid}`

`PATCH` методы (`/category/{categoryUuid}` и `/expense/{expenseUuid}`) поддерживают partial update:
можно передавать только те поля, которые нужно изменить.

## Примеры: запрос -> ответ

### GET /monitor/health

Request:

```bash
curl -X GET "http://localhost:3000/monitor/health"
```

Response (`200 OK`):

```text
OK
```

### POST /account/

Request:

```bash
curl -X POST "http://localhost:3000/account/" \
  -H "Content-Type: application/json" \
  -d '{
    "first_name":"Ivan",
    "last_name":"Petrov",
    "email":"ivan@example.com",
    "password":"strongpass123"
  }'
```

Response (`201 Created`):

```json
{
  "data": {
    "account": {
      "uuid": "f24dff89-3539-4d42-b4d7-b43d7bfbf7f4",
      "first_name": "Ivan",
      "last_name": "Petrov",
      "email": "ivan@example.com",
      "created_at": "2026-03-09T03:00:00Z",
      "updated_at": "2026-03-09T03:00:00Z"
    },
    "token": {
      "access_token": "<JWT>",
      "token_type": "Bearer",
      "exp": 1773025200
    }
  }
}
```

### POST /login

Request:

```bash
curl -X POST "http://localhost:3000/login" \
  -H "Content-Type: application/json" \
  -d '{
    "email":"ivan@example.com",
    "password":"strongpass123"
  }'
```

Response (`200 OK`):

```json
{
  "data": {
    "access_token": "<JWT>",
    "token_type": "Bearer",
    "exp": 1773025200
  }
}
```

### GET /account/

Request:

```bash
curl -X GET "http://localhost:3000/account/" \
  -H "Authorization: Bearer <JWT>"
```

Response (`200 OK`):

```json
{
  "data": {
    "uuid": "f24dff89-3539-4d42-b4d7-b43d7bfbf7f4",
    "first_name": "Ivan",
    "last_name": "Petrov",
    "email": "ivan@example.com",
    "created_at": "2026-03-09T03:00:00Z",
    "updated_at": "2026-03-09T03:00:00Z"
  }
}
```

### POST /category/

Request:

```bash
curl -X POST "http://localhost:3000/category/" \
  -H "Authorization: Bearer <JWT>" \
  -H "Content-Type: application/json" \
  -d '{
    "name":"Food",
    "description":"Daily meals"
  }'
```

Response (`201 Created`):

```json
{
  "data": {
    "uuid": "62071f4f-1f62-4e65-9f89-5bf5f1be9d53",
    "name": "Food",
    "description": "Daily meals",
    "account_uuid": "f24dff89-3539-4d42-b4d7-b43d7bfbf7f4",
    "created_at": "2026-03-09T03:05:00Z",
    "updated_at": "2026-03-09T03:05:00Z"
  }
}
```

### PATCH /category/{categoryUuid}

Request:

```bash
curl -X PATCH "http://localhost:3000/category/62071f4f-1f62-4e65-9f89-5bf5f1be9d53" \
  -H "Authorization: Bearer <JWT>" \
  -H "Content-Type: application/json" \
  -d '{
    "name":"Food & Drinks",
    "description":"Meals and coffee"
  }'
```

Response (`200 OK`):

```json
{
  "data": {
    "uuid": "62071f4f-1f62-4e65-9f89-5bf5f1be9d53",
    "name": "Food & Drinks",
    "description": "Meals and coffee",
    "account_uuid": "f24dff89-3539-4d42-b4d7-b43d7bfbf7f4",
    "created_at": "2026-03-09T03:05:00Z",
    "updated_at": "2026-03-09T03:15:00Z"
  }
}
```

### GET /category/

Request:

```bash
curl -X GET "http://localhost:3000/category/" \
  -H "Authorization: Bearer <JWT>"
```

Response (`200 OK`):

```json
{
  "data": [
    {
      "uuid": "62071f4f-1f62-4e65-9f89-5bf5f1be9d53",
      "name": "Food & Drinks",
      "description": "Meals and coffee",
      "account_uuid": "f24dff89-3539-4d42-b4d7-b43d7bfbf7f4",
      "created_at": "2026-03-09T03:05:00Z",
      "updated_at": "2026-03-09T03:15:00Z"
    }
  ]
}
```

### GET /category/{categoryUuid}

Request:

```bash
curl -X GET "http://localhost:3000/category/62071f4f-1f62-4e65-9f89-5bf5f1be9d53" \
  -H "Authorization: Bearer <JWT>"
```

Response (`200 OK`):

```json
{
  "data": {
    "uuid": "62071f4f-1f62-4e65-9f89-5bf5f1be9d53",
    "name": "Food & Drinks",
    "description": "Meals and coffee",
    "account_uuid": "f24dff89-3539-4d42-b4d7-b43d7bfbf7f4",
    "created_at": "2026-03-09T03:05:00Z",
    "updated_at": "2026-03-09T03:15:00Z"
  }
}
```

### DELETE /category/{categoryUuid}

Request:

```bash
curl -X DELETE "http://localhost:3000/category/62071f4f-1f62-4e65-9f89-5bf5f1be9d53" \
  -H "Authorization: Bearer <JWT>"
```

Response (`200 OK`):

```json
{
  "data": "OK"
}
```

### POST /expense/

Request:

```bash
curl -X POST "http://localhost:3000/expense/" \
  -H "Authorization: Bearer <JWT>" \
  -H "Content-Type: application/json" \
  -d '{
    "amount": 1599,
    "name":"Lunch",
    "description":"Business lunch",
    "category_uuid":"62071f4f-1f62-4e65-9f89-5bf5f1be9d53",
    "spent_at":"2026-03-01"
  }'
```

Response (`201 Created`):

```json
{
  "data": {
    "uuid": "f7f7d2d2-c7c2-49cc-b8cd-e16ce9e5abdf",
    "amount": 1599,
    "name": "Lunch",
    "description": "Business lunch",
    "account_uuid": "f24dff89-3539-4d42-b4d7-b43d7bfbf7f4",
    "category_uuid": "62071f4f-1f62-4e65-9f89-5bf5f1be9d53",
    "spent_at": "2026-03-01",
    "created_at": "2026-03-09T03:10:00Z",
    "updated_at": "2026-03-09T03:10:00Z"
  }
}
```

### PATCH /expense/{expenseUuid}

Request:

```bash
curl -X PATCH "http://localhost:3000/expense/f7f7d2d2-c7c2-49cc-b8cd-e16ce9e5abdf" \
  -H "Authorization: Bearer <JWT>" \
  -H "Content-Type: application/json" \
  -d '{
    "amount": 1799,
    "name":"Lunch with coffee",
    "description":"Business lunch and cappuccino",
    "spent_at":"2026-03-02"
  }'
```

Response (`200 OK`):

```json
{
  "data": {
    "uuid": "f7f7d2d2-c7c2-49cc-b8cd-e16ce9e5abdf",
    "amount": 1799,
    "name": "Lunch with coffee",
    "description": "Business lunch and cappuccino",
    "account_uuid": "f24dff89-3539-4d42-b4d7-b43d7bfbf7f4",
    "category_uuid": "62071f4f-1f62-4e65-9f89-5bf5f1be9d53",
    "spent_at": "2026-03-02",
    "created_at": "2026-03-09T03:10:00Z",
    "updated_at": "2026-03-09T03:20:00Z"
  }
}
```

### POST /expense/filter

Request:

```bash
curl -X POST "http://localhost:3000/expense/filter" \
  -H "Authorization: Bearer <JWT>" \
  -H "Content-Type: application/json" \
  -d '{
    "category_uuid":"62071f4f-1f62-4e65-9f89-5bf5f1be9d53",
    "from":"2026-03-01",
    "to":"2026-03-31",
    "limit":25,
    "offset":0
  }'
```

Response (`200 OK`):

```json
{
  "data": [
    {
      "uuid": "f7f7d2d2-c7c2-49cc-b8cd-e16ce9e5abdf",
      "amount": 1799,
      "name": "Lunch with coffee",
      "description": "Business lunch and cappuccino",
      "account_uuid": "f24dff89-3539-4d42-b4d7-b43d7bfbf7f4",
      "category_uuid": "62071f4f-1f62-4e65-9f89-5bf5f1be9d53",
      "spent_at": "2026-03-02",
      "created_at": "2026-03-09T03:10:00Z",
      "updated_at": "2026-03-09T03:20:00Z"
    }
  ]
}
```

### GET /expense/{expenseUuid}

Request:

```bash
curl -X GET "http://localhost:3000/expense/f7f7d2d2-c7c2-49cc-b8cd-e16ce9e5abdf" \
  -H "Authorization: Bearer <JWT>"
```

Response (`200 OK`):

```json
{
  "data": {
    "uuid": "f7f7d2d2-c7c2-49cc-b8cd-e16ce9e5abdf",
    "amount": 1799,
    "name": "Lunch with coffee",
    "description": "Business lunch and cappuccino",
    "account_uuid": "f24dff89-3539-4d42-b4d7-b43d7bfbf7f4",
    "category_uuid": "62071f4f-1f62-4e65-9f89-5bf5f1be9d53",
    "spent_at": "2026-03-02",
    "created_at": "2026-03-09T03:10:00Z",
    "updated_at": "2026-03-09T03:20:00Z"
  }
}
```

### DELETE /expense/{expenseUuid}

Request:

```bash
curl -X DELETE "http://localhost:3000/expense/f7f7d2d2-c7c2-49cc-b8cd-e16ce9e5abdf" \
  -H "Authorization: Bearer <JWT>"
```

Response (`200 OK`):

```json
{
  "data": "OK"
}
```

## Структура репозитория

```text
cmd/
  api/
internal/
  app/
  bootstrap/
  config/
  domain/
  platform/
  query/
  repository/postgres/
  security/
  transport/httpx/
  usecase/
migrations/
```
