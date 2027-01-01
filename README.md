# Order Service

Владеет заказами и их жизненным циклом.

## Разработка ()
```bash
docker compose \
  -f compose.yaml \
  -f compose.dev.yaml \
  up -d --build
```

## Структура
- cmd/ — сервер и мигратор.
- internal/ — реализация сервиса.
- migrations/ — SQL миграции.
- infra/ — локальная инфраструктура.
- tests/ — интеграционные проверки.

Контракты: отдельный репозиторий contracts.
