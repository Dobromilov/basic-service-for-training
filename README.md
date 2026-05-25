# tasks-svc-s06

REST-сервис для аудита безопасности, вариант `433 / s06`, порт `8176`.

## API

| Метод | Путь |
| --- | --- |
| `GET` | `/health` |
| `GET`, `POST` | `/api/tasks` |
| `GET`, `PUT`, `PATCH`, `DELETE` | `/api/tasks/{id}` |

Поле варианта: `due`.

## Запуск

```bash
make test
make docker-build
docker run --rm -p 8176:8176 tasks-svc-s06
```

Результаты аудита находятся в `audit.md`.
