## Subscriptions Service

HTTP-сервис для управления пользовательскими подписками и расчёта их суммарной стоимости за период.

### Требования

- Go 1.25+ (go.mod указывает `go 1.25.5`)
- PostgreSQL
- Переменная окружения `POSTGRES_URL`, например:

```bash
export POSTGRES_URL="postgres://user:password@localhost:5432/subscriptions?sslmode=disable"
```

### Локальный запуск

#### Вариант 1: Docker Compose

```bash
docker compose up --build
```

Compose поднимет PostgreSQL и приложение, применит миграции и откроет API на `http://localhost:8081`.

#### Вариант 2: локально без Docker

1. Подними PostgreSQL локально и создай БД.
2. Установи переменную `POSTGRES_URL`.
3. Примени миграции (можно через любой миграционный инструмент, пример для `psql`):

```bash
psql "$POSTGRES_URL" -f migrations/000001_init.up.sql
```

4. Запусти сервис:

```bash
go run ./cmd
```

Сервер стартует на `http://localhost:8081`.

### API

Основные эндпоинты:

- `POST /subscriptions` — создать подписку.
- `GET /subscriptions` — получить список подписок (поддерживает пагинацию `page`, `pageSize`).
- `GET /subscriptions/{id}` — получить подписку по ID.
- `PATCH /subscriptions/{id}` — частичное обновление подписки (`service_name`, `price`, `start_date`, `end_date`).
- `DELETE /subscriptions/{id}` — удалить подписку.
- `GET /subscriptions/total` — суммарная стоимость подписок за период:
  - обязательные параметры: `startDate`, `endDate` (формат `MM-YYYY`);
  - опциональные фильтры: `userId` (UUID), `serviceName`.

Формат дат в API: строки вида `MM-YYYY`. В БД даты хранятся как `DATE`.

### Swagger / OpenAPI

Спецификация OpenAPI находится в `docs/swagger.yaml`.

Её можно открыть, например, в редакторе Swagger:

1. Открой `https://editor.swagger.io`.
2. Скопируй содержимое `docs/swagger.yaml` и вставь в редактор.

### Логирование

Логи пишутся:

- в stdout (консоль);
- в файл `logs/app.log`.

Используется стандартный логгер `log/slog` в формате JSON.

### Graceful shutdown

Сервис корректно завершает работу:

- подписывается на сигналы `SIGINT`/`SIGTERM`;
- даёт до 10 секунд на завершение текущих запросов перед остановкой.

### Тесты

Тесты лежат в пакете `internal/server` и покрывают базовую валидацию хендлера `GET /subscriptions/total`.

Запуск тестов:

```bash
go test ./...
```

