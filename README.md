# tasks-svc-s06

Небольшой Go-сервис для задания по автоматизации CI/CD. Сервис хранит задачи в памяти и отдает REST API по варианту `433 / s06`.

## Вариант

Для недели CI/CD из большого JSON оставлены только поля, которые нужны сервису и пайплайну. Kubernetes, gRPC и GraphQL здесь не используются.

```json
{
  "group": "433",
  "student_id": "s06",
  "week": "14",
  "resource": "tasks",
  "service": {
    "name": "tasks-svc-s06",
    "port": 8216
  },
  "project_code": "tasks-s06",
  "registry_image": "docker.io/<dockerhub-username>/tasks-svc-s06"
}
```

## API

Базовый адрес при локальном запуске: `http://localhost:8216`.

| Метод | Путь | Описание |
| --- | --- | --- |
| `GET` | `/health` | Проверка состояния |
| `GET` | `/api/tasks` | Список задач |
| `POST` | `/api/tasks` | Создать задачу |
| `GET` | `/api/tasks/{id}` | Получить задачу |
| `PATCH` / `PUT` | `/api/tasks/{id}` | Обновить задачу |
| `DELETE` | `/api/tasks/{id}` | Удалить задачу |

Пример создания:

```bash
curl -X POST http://localhost:8216/api/tasks \
  -H 'Content-Type: application/json' \
  -d '{"title":"configure ci","due":"2026-05-21"}'
```

## Локальный запуск

```bash
make run
```

Проверки:

```bash
make lint
make test
make docker-build
```

Docker:

```bash
make docker-build
docker run --rm -p 8216:8216 tasks-svc-s06
```

## CI/CD

Pipeline описан в `.github/workflows/main.yml`.

Этапы:

1. **Lint**: для Go вместо `flake8/pylint` используется связка `gofmt` и `go vet`.
2. **Test**: `go test -v ./...` запускает unit-тесты.
3. **Build**: после успешных lint/test собирается Linux-бинарник и Docker image.
4. **Publish**: если в GitHub Actions заданы secrets `DOCKERHUB_USERNAME` и `DOCKERHUB_TOKEN`, образ публикуется в Docker Hub. Если secrets не заданы, образ сохраняется как artifact.

Кэширование:

- `actions/setup-go` кэширует Go modules.
- `docker/build-push-action` использует `cache-from: type=gha` и `cache-to: type=gha,mode=max` для кэша Docker-слоев.

Для публикации в Docker Hub нужно добавить secrets в настройках репозитория:

- `DOCKERHUB_USERNAME`: имя пользователя Docker Hub.
- `DOCKERHUB_TOKEN`: access token Docker Hub, а не обычный пароль.

## Вопросы для самопроверки

### В чем разница между Continuous Integration, Continuous Delivery и Continuous Deployment?

**Continuous Integration** — частое объединение изменений в общую ветку с автоматическими проверками: lint, тесты, сборка. Цель — быстро находить ошибки интеграции.

**Continuous Delivery** — следующий шаг: после проверок приложение автоматически собирается и готовится к релизу, но выкладку в production запускает человек.

**Continuous Deployment** — выкладка тоже автоматическая: если pipeline прошел успешно, новая версия сама попадает в production.

### Почему тесты должны запускаться до сборки Docker образа или хотя бы до его пуша?

Так pipeline быстрее отбрасывает плохой код. Нет смысла тратить время на сборку и публикацию образа, если unit-тесты уже показывают, что приложение сломано. Особенно важно не пушить непроверенный image в registry, потому что его могут случайно взять для деплоя.

### Зачем нужно кэширование зависимостей в CI пайплайне?

Кэш уменьшает время выполнения pipeline. CI не скачивает Go modules и не пересобирает одинаковые Docker-слои с нуля при каждом запуске. Это экономит минуты, снижает нагрузку на registry и делает обратную связь быстрее.

### Что такое Secret в контексте CI/CD? Как безопасно передать пароль от Docker Hub в пайплайн?

Secret — это защищенная переменная для чувствительных данных: токенов, паролей, ключей. Пароль или токен Docker Hub нельзя хранить в коде. Его нужно добавить в настройки GitHub repository secrets, например `DOCKERHUB_USERNAME` и `DOCKERHUB_TOKEN`, а workflow получит их через `${{ secrets.DOCKERHUB_TOKEN }}`. Лучше использовать Docker Hub access token с ограниченными правами.

### Что такое Matrix Build?

Matrix Build — запуск одной и той же job в нескольких вариантах параметров. Например, можно проверить сервис на нескольких версиях Go или под разными ОС. В workflow используется матрица `go-version`, сейчас там один вариант `1.25.x`, но список легко расширить.

### Почему нельзя хранить конфиги продуктовой среды в репозитории кода или можно, но осторожно?

В репозитории нельзя хранить секреты и чувствительные production-настройки: пароли, приватные ключи, реальные DSN, токены. Их могут увидеть лишние люди или они останутся в истории git. Безопаснее хранить шаблоны и безопасные значения по умолчанию в коде, а реальные production-конфиги передавать через secrets, переменные окружения или отдельное защищенное хранилище.
