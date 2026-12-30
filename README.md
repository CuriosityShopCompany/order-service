# Order Service

Владеет заказами и их жизненным циклом.

## Разработка (после реализации Makefile)
```bash
cp .env.example .env
make infra-up
make migrate-up
make run
make test
```

## Структура
- cmd/ — сервер и мигратор.
- internal/ — реализация сервиса.
- migrations/ — SQL миграции.
- infra/ — локальная инфраструктура.
- tests/ — интеграционные проверки.

Контракты: отдельный репозиторий contracts.
