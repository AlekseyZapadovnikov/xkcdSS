# XKCD Search System

<p align="center">
  <img src="img.png" alt="XKCD Search System Architecture" width="600"/>
</p>

Микросервисная поисковая система для комиксов с сайта [xkcd.com](https://xkcd.com), написанная на Go. Система обеспечивает полнотекстовый поиск по комиксам с использованием базы данных и инвертированного индекса, событийно-ориентированное обновление индекса через NATS, а также отдельный frontend-сервис для публичного поиска и администрирования.

Инфраструктура: **PostgreSQL 18** (:5432), **NATS** (:4222), **pgAdmin** (:18888). Для локального запуска доступны Docker Compose и Kubernetes-манифесты для minikube.

### Поток данных

1. `Update` загружает комиксы с xkcd.com, нормализует текст через `Words`, сохраняет в PostgreSQL
2. `Update` публикует `{"signal":"update","ids":[...]}` в NATS-топик `xkcd.db.updated`
3. `Search` подписан на топик и инкрементально обновляет in-memory инвертированный индекс
4. `API` предоставляет REST-эндпоинты: `/api/search` (поиск по БД) и `/api/isearch` (поиск по индексу)
5. `Frontend` отдает web-интерфейс, проксирует `/api/*` в `API` и хранит JWT в HttpOnly cookie

---

## Микросервисы

### Frontend — web-интерфейс (`:28083` в Docker Compose)

Отдельный Go HTTP-сервис с embedded-статикой. Отдает публичную страницу поиска (`/`), админскую страницу (`/admin`) и статические ресурсы (`/assets/`, `/admin-assets/`). Запросы `/api/*` проксируются в REST API, заданный через `API_BASE_URL`; после успешного `/api/login` токен сохраняется в HttpOnly cookie `api_token` и автоматически передается в API как `Authorization: Token <token>`. Скрипт `/assets/search.js` генерируется динамически: frontend подставляет в него случайные рекомендации xkcd и запрещает кэширование.

### API — REST-шлюз (`:28080`)

Единая точка входа для пользователей. Принимает HTTP-запросы и маршрутизирует их к внутренним gRPC-сервисам. Содержит цепочку middleware: таймаут, логирование, метрики, контроль конкурентности, рейт-лимитер, JWT-авторизация.

### Words — сервис нормализации (`:28081`)

Обрабатывает текст поисковых запросов: стемминг (snowball) и удаление стоп-слов. Используется сервисами Update и Search для приведения текста к канонической форме.

### Update — загрузчик комиксов (`:28082`)

Загружает комиксы с xkcd.com с заданной конкурентностью, нормализует описания через Words, сохраняет в PostgreSQL и публикует события об обновлениях в NATS.

### Search — поисковый сервис (`:28083`)

Выполняет поиск двумя способами:
- **DB Search** — прямой запрос к PostgreSQL
- **Index Search** — поиск по in-memory инвертированному индексу

Подписан на NATS-топик `xkcd.db.updated` для автоматического обновления индекса.

---

## REST API

### Публичные эндпоинты

| Метод  | Путь              | Описание                                  | Параметры                    |
|--------|-------------------|-------------------------------------------|------------------------------|
| `GET`  | `/api/ping`       | Проверка доступности всех сервисов        | —                            |
| `GET`  | `/api/words`      | Нормализация фразы (стемминг, стоп-слова) | `phrase` (обязательный)      |
| `GET`  | `/api/search`     | Полнотекстовый поиск по базе данных       | `phrase`, `limit` (по умолч. 10) |
| `GET`  | `/api/isearch`    | Полнотекстовый поиск по инвертированному индексу | `phrase`, `limit` (по умолч. 10) |
| `GET`  | `/api/db/status`  | Статус обновления БД (`idle` / `running`) | —                            |
| `GET`  | `/api/db/stats`   | Статистика БД                             | —                            |
| `POST` | `/api/login`      | Получение JWT-токена                      | `{"name": "...", "password": "..."}` |

### Защищённые эндпоинты (требуют JWT)

| Метод    | Путь             | Описание                       | Заголовок                       |
|----------|------------------|--------------------------------|---------------------------------|
| `POST`   | `/api/db/update` | Запуск обновления комиксов     | `Authorization: Token <token>`  |
| `DELETE` | `/api/db`        | Очистка базы данных            | `Authorization: Token <token>`  |

### Примеры ответов

**`GET /api/ping`**
```json
{
  "replies": {
    "api": "ok",
    "words": "ok",
    "update": "ok",
    "search": "ok"
  }
}
```

**`GET /api/search?phrase=python&limit=5`**
```json
{
  "comics": [
    { "id": 353, "url": "https://xkcd.com/353/" },
    { "id": 413, "url": "https://xkcd.com/413/" }
  ],
  "total": 2
}
```

**`GET /api/db/stats`**
```json
{
  "words_total": 52840,
  "words_unique": 8321,
  "comics_total": 3100,
  "comics_fetched": 3100
}
```

**`GET /api/db/status`**
```json
{
  "status": "idle"
}
```

**`POST /api/login`** (тело: `{"name": "admin", "password": "password"}`)
```
eyJhbGciOiJIUzI1NiIs...
```

---

## Быстрый старт

### Требования

- [Podman](https://podman.io/) или [Docker](https://www.docker.com/)
- Make

### Запуск через Docker Compose

```bash
# Запустить все сервисы
make up

# Остановить
make down

# Полный цикл: очистка -> запуск -> тесты -> очистка
make test
```

После запуска API доступен на `http://localhost:28080`, web-интерфейс — на `http://localhost:28083`, админская страница — на `http://localhost:28083/admin`.

Frontend можно запустить локально поверх поднятого Docker Compose окружения:

```bash
cd search-services/frontend
FRONTEND_ADDRESS=:28085 API_BASE_URL=http://localhost:28080 go run .
```

После этого web-интерфейс доступен на `http://localhost:28085`, админская страница — на `http://localhost:28085/admin`.

### Запуск в Kubernetes через minikube

Манифесты находятся в `deploy/base` и разворачивают namespace `xkcdss`: PostgreSQL, NATS, `words`, `update`, `search`, `api` и `frontend`. Конфигурация передается через `ConfigMap` и `Secret`, без монтирования локальных `config.yaml`.

Требования:

- minikube
- kubectl
- Docker

Соберите dev-образы прямо в Docker daemon minikube, потому что Kubernetes использует локальные теги `*:dev` с `imagePullPolicy: IfNotPresent`:

```bash
eval "$(minikube -p minikube docker-env)"

docker build -t api:dev -f search-services/Dockerfile.api search-services
docker build -t frontend:dev -f search-services/Dockerfile.frontend search-services
docker build -t words:dev -f search-services/Dockerfile.words search-services
docker build -t update:dev -f search-services/Dockerfile.update search-services
docker build -t search:dev -f search-services/Dockerfile.search search-services
```

Примените манифесты и дождитесь готовности сервисов:

```bash
kubectl apply -k deploy/base

kubectl rollout status deployment/words -n xkcdss
kubectl rollout status deployment/update -n xkcdss
kubectl rollout status deployment/search -n xkcdss
kubectl rollout status deployment/api -n xkcdss
kubectl rollout status deployment/frontend -n xkcdss

kubectl get pods -n xkcdss
```

Frontend выставлен наружу через сервис `frontend`. В minikube получить URL можно так:

```bash
minikube service frontend -n xkcdss --url
```

API внутри кластера доступен как `http://api:8080`. Для прямого доступа с хоста можно открыть port-forward:

```bash
kubectl port-forward svc/api -n xkcdss 28080:8080
```

Если после изменения кода pod запускает старую версию образа, пересоберите нужный образ в Docker daemon minikube с `--no-cache` и перезапустите deployment:

```bash
docker build --no-cache -t update:dev -f search-services/Dockerfile.update search-services
kubectl rollout restart deployment/update -n xkcdss
```

### Другие команды

```bash
make lint     # Линтинг всех Go-модулей
make proto    # Генерация protobuf-кода
make tools    # Установка protoc, grpcurl, golangci-lint и др.
make clean    # Остановить сервисы и удалить volumes
```

---

## Технологии

- **Go 1.25** — основной язык
- **gRPC / Protobuf** — межсервисное взаимодействие
- **PostgreSQL 18** (pgx/v5) — хранение данных
- **NATS** — событийная шина для обновления индекса
- **Grafana** - отслеживание метрик и графики
- **VictoriaMetrics** — HTTP-метрики (Prometheus-формат)
- **sqlc** — генерация Go-кода из SQL
- **golang-migrate** — миграции БД
- **snowball** — стемминг
- **cleanenv** — конфигурация
- **golang-jwt** — JWT-авторизация

---

## Структура проекта

```
xkcdSS/
├── search-services/
│   ├── api/          # REST-шлюз (config, logger, REST/gRPC-адаптеры, middleware)
│   ├── frontend/     # Web UI, reverse proxy к API, embedded static assets
│   ├── words/        # Нормализация текста (snowball-стемминг)
│   ├── update/       # Загрузчик комиксов (xkcd-клиент, sqlc, NATS, gRPC к words)
│   └── search/       # Поиск (sqlc, in-memory индекс, NATS-подписка)
├── deploy/base/      # Kubernetes-манифесты для minikube
├── tests/            # Интеграционные тесты
├── compose.yaml      # Конфигурация контейнеров
└── Makefile          # Команды сборки, запуска, тестирования
```

Каждый сервис следует гексагональной (clean) архитектуре:
- `core/` — доменный слой (порты/интерфейсы, бизнес-логика, модели)
- `adapters/` — инфраструктура (gRPC, БД, HTTP-клиенты, брокер сообщений)

Frontend имеет более простой HTTP-слой:
- `internal/handlers/` — маршруты, reverse proxy к API, cookie-авторизация, рекомендации
- `internal/view/` — embedded public/admin static assets
- `internal/config/` — чтение `FRONTEND_ADDRESS` и `API_BASE_URL`

---

## Схема базы данных

```sql
CREATE TABLE comics (
    id    INT PRIMARY KEY,
    url   TEXT NOT NULL,
    words TEXT[] NOT NULL DEFAULT '{}'
);
```

## Мониторинг и метрики

API-сервис собирает метрики в формате Prometheus с помощью VictoriaMetrics. Метрики доступны на `GET /metrics`.

### Собираемые метрики

Гистограмма `http_request_duration_seconds` — время выполнения HTTP-запросов, разбитое по статус-коду и маршруту:

```
http_request_duration_seconds{status="200", url="/api/search"}
http_request_duration_seconds{status="401", url="/api/db/update"}
http_request_duration_seconds{status="429", url="/api/isearch"}
```

### Grafana

Для визуализации метрик можно подключить [Grafana](https://grafana.com/) к эндпоинту `http://localhost:28080/metrics`:

1. Добавить Prometheus data source с URL `http://localhost:28080/metrics` (или через VictoriaMetrics agent)
2. Создать дашборд с графиками:
   - **Latency (p50/p95/p99)** — `histogram_quantile(0.99, rate(http_request_duration_seconds_bucket[5m]))`
   - **RPS по эндпоинтам** — `rate(http_request_duration_seconds_count[1m])`
   - **Доля ошибок** — `rate(http_request_duration_seconds_count{status=~"5.."}[5m]) / rate(http_request_duration_seconds_count[5m])`

### Пример запроса метрик

```bash
curl -s http://localhost:28080/metrics
```

## Тестирование

Unit-тесты расположены рядом с тестируемым кодом в `search-services/*/.../*_test.go`.
Запускаются по всем сервисам с расчетом покрытия:

```bash
make cover
```

Команда запускает `go test` для `api`, `update`, `search` и `words`, формирует профили покрытия в `tests/coverage/` и HTML-отчет `cover.html`.

E2E тесты расположены в `tests/`. Запускаются против запущенного кластера:

```bash
make run-tests
```

Тестовые файлы: `common_test.go` (пинг), `search_test.go`, `update_test.go`, `middleware_test.go`.
