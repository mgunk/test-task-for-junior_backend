# Task Service

Сервис для управления задачами с HTTP API на Go.

## Требования

- Go `1.23+`
- Docker и Docker Compose

## Быстрый запуск через Docker Compose

```bash
docker compose up --build
```

После запуска сервис будет доступен по адресу `http://localhost:8080`.

Если `postgres` уже запускался ранее со старой схемой, пересоздай volume:

```bash
docker compose down -v
docker compose up --build
```

Причина в том, что SQL-файл из `migrations/0001_create_tasks.up.sql` монтируется в `docker-entrypoint-initdb.d` и применяется только при инициализации пустого data volume.

## Swagger

Swagger UI:

```text
http://localhost:8080/swagger/
```

OpenAPI JSON:

```text
http://localhost:8080/swagger/openapi.json
```

## API

Базовый префикс API:

```text
/api/v1
```

Основные маршруты:

- `POST /api/v1/tasks`
- `GET /api/v1/tasks`
- `GET /api/v1/tasks/{id}`
- `PUT /api/v1/tasks/{id}`
- `DELETE /api/v1/tasks/{id}`

### Настройка частоты задач

В `POST /api/v1/tasks` и `PUT /api/v1/tasks/{id}` можно передавать поле `frequency`.

Поддерживаемые типы:

- `daily` - каждый `n`-й день (`every_n_days` > 0)
- `monthly` - по номеру дня месяца (`day_of_month` от 1 до 30)
- `specific_dates` - по конкретным датам (`specific_dates` в формате `YYYY-MM-DD`)
- `month_parity` - только по четным/нечетным дням месяца (`month_parity`: `even` или `odd`)
