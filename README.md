# SalesTracker

CRUD-сервис для учета доходов и расходов с аналитикой по данным в PostgreSQL.

## Возможности

- CRUD для записей: `POST /items`, `GET /items`, `GET /items/{id}`, `PUT /items/{id}`, `DELETE /items/{id}`
- аналитика: сумма, среднее, количество, медиана, 90-й перцентиль
- фильтры по периоду, типу и категории
- сортировка по дате, сумме, категории, типу и дате создания
- группировка аналитики по дням, неделям, месяцам, категориям и типу
- CSV-экспорт: `GET /items.csv`
- простой веб-интерфейс без фреймворков
- Swagger UI

## Запуск

```bash
docker compose up --build
```

После запуска:

- frontend: http://localhost:3000
- backend API: http://localhost:8080
- Swagger UI: http://localhost:8081
- PostgreSQL: `localhost:5432`

## Пример API

```bash
curl -X POST http://localhost:8080/items \
  -H 'Content-Type: application/json' \
  -d '{"type":"income","amount":2500,"category":"sales","occurred_at":"2026-05-16","note":"first order"}'
```

```bash
curl 'http://localhost:8080/analytics?from=2026-05-01&to=2026-05-31&group_by=day'
```
