# profiles-svc-s06

REST-сервис для нагрузочного тестирования, вариант `433 / s06`, порт `8205`.

## API

| Метод | Путь |
| --- | --- |
| `GET` | `/health` |
| `GET`, `POST` | `/api/profiles` |
| `GET`, `PUT`, `PATCH`, `DELETE` | `/api/profiles/{id}` |

Поле варианта: `phone`.

## Запуск

```bash
make test
make docker-build
docker run --rm --cpus=0.5 -p 8205:8205 profiles-svc-s06
```

Результаты нагрузочного тестирования находятся в `analysis.md`.
