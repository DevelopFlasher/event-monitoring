# Event Monitoring System

Микросервисная ИТ-система мониторинга и анализа событий в распределённых информационных системах (дипломный MVP).

## Описание

Система принимает события от внешних сервисов и генератора, сохраняет их в PostgreSQL, публикует в Kafka, обрабатывает по правилам анализа, создаёт инциденты и отображает данные в React-интерфейсе и Grafana.

**Полный цикл:** генерация → приём → БД → Kafka → обработка → правила → инцидент → UI / Grafana.

## Архитектура

```
[event-generator] ──HTTP──► [event-ingestion] ──► PostgreSQL
                                │
                                └──► Kafka (topic: events)
                                         │
                                         ▼
                               [event-processor] ──► PostgreSQL
                                         │              (incidents, audit)
                                         ▼
[React frontend] ◄──HTTP──► [api-service] ◄──► PostgreSQL
[Grafana] ◄──────────────────────────────────► PostgreSQL
```

## Состав сервисов

| Сервис | Назначение | Порт (host) |
|--------|------------|-------------|
| `postgres` | Хранение данных | 5432 |
| `kafka` | Очередь событий | 9092 |
| `event-ingestion` | Приём и публикация событий | 8081 |
| `event-processor` | Обработка из Kafka, правила, инциденты | — |
| `api` | REST API для UI | 8080 |
| `frontend` | React SPA (nginx) | 3000 |
| `grafana` | Аналитика | 3002 |
| `event-generator` | Тестовые события | — |

## Стек

- Go 1.22, Chi, pgx, kafka-go, JWT
- PostgreSQL 16
- Apache Kafka 3.8 (официальный образ `apache/kafka`, KRaft)
- React 18 + Vite + TypeScript
- Grafana 10
- Docker Compose

## Запуск

### Требования

- Docker Desktop / Docker Engine + Docker Compose v2
- 4+ GB RAM для Kafka и сборки образов

### Команды

```bash
cd event-monitoring
docker compose up --build -d
```

Первый запуск занимает 3–10 минут (сборка Go-образов и npm).

Проверка статуса:

```bash
docker compose ps
```

Остановка:

```bash
docker compose down
```

С удалением данных БД:

```bash
docker compose down -v
```

## Адреса

| Компонент | URL |
|-----------|-----|
| Frontend | http://localhost:3000 |
| API | http://localhost:8080 |
| Ingestion | http://localhost:8081 |
| Grafana | http://localhost:3002 |

## Тестовые учётные записи

| Email | Пароль | Роль |
|-------|--------|------|
| admin@example.com | admin123 | admin |
| analyst@example.com | analyst123 | analyst |

**Grafana:** `admin` / `grafana`

## Демонстрационный сценарий

1. Запустите `docker compose up --build -d`.
2. Дождитесь healthy-статуса `postgres` и `kafka` (`docker compose ps`).
3. Откройте http://localhost:3000 и войдите как `admin@example.com` / `admin123`.
4. На **Dashboard** — сводка событий и инцидентов.
5. **События** — фильтры, список; откройте карточку и JSON payload.
6. **Инциденты** — измените статус, посмотрите историю действий.
7. **Правила** — просмотр seed-правил анализа.
8. Подождите 1–2 минуты: `event-generator` шлёт события каждые 5 с.
9. Обновите списки — новые события со статусами `processed` / `incident_created`.
10. **Отчёты / Grafana** → http://localhost:3002, dashboard **Event Monitoring Analytics**.

## Основные API

Базовый URL: `http://localhost:8080`

### Авторизация

```http
POST /api/v1/auth/login
Content-Type: application/json

{"email":"admin@example.com","password":"admin123"}
```

Ответ: `{ "token": "...", "user": { "id", "email", "role" } }`

Далее: `Authorization: Bearer <token>`

### События

- `GET /api/v1/events?source=&event_type=&severity=&status=&from=&to=`
- `GET /api/v1/events/{id}`

### Инциденты

- `GET /api/v1/incidents?status=&severity=&source=&from=&to=`
- `GET /api/v1/incidents/{id}`
- `PATCH /api/v1/incidents/{id}/status` — body: `{"status":"in_progress"}`
- `GET /api/v1/incidents/{id}/audit`

### Правила (admin — создание/изменение)

- `GET /api/v1/rules`
- `GET /api/v1/rules/{id}`
- `POST /api/v1/rules` (admin)
- `PUT /api/v1/rules/{id}` (admin)

### Прочее

- `GET /api/v1/dashboard`
- `GET /api/v1/audit` (admin)
- `GET /api/v1/auth/me`

### Приём событий (ingestion)

```http
POST http://localhost:8081/api/v1/events
```

Пример тела — см. ТЗ (source, event_type, severity, occurred_at, payload).

## Роли

| Право | admin | analyst |
|-------|:-----:|:-------:|
| Просмотр событий | ✓ | ✓ |
| Просмотр инцидентов | ✓ | ✓ |
| Изменение статуса инцидента | ✓ | ✓ |
| История по инциденту | ✓ | ✓ |
| Правила (просмотр) | ✓ | ✓ |
| Правила (создание/изменение) | ✓ | — |
| Журнал действий (общий) | ✓ | — |
| Отчёты / Grafana | ✓ | ✓ |

Проверка прав — на backend (JWT + middleware).

## Логика обработки событий

1. **Ingestion** валидирует поля, пишет в `events` (status `new`), публикует в Kafka.
2. **Processor** читает сообщение, загружает активные `analysis_rules`.
3. Для каждого правила проверяются условия (`equals`, `not_equals`, `greater_than`, `less_than`, `contains`) по полям события и `payload.*`.
4. При совпадении создаётся `incident`, запись в `audit_log`, статус события `incident_created`.
5. Если правило не сработало — статус `processed`.
6. Все значимые действия фиксируются в `audit_log`.

## Переменные окружения

См. `.env.example`. Для production обязательно смените `JWT_SECRET` и пароли PostgreSQL.

## Troubleshooting

### Kafka не становится healthy

- Первый запуск Kafka может занять 60–90 с — подождите, пока статус станет `healthy`.
- Проверьте логи: `docker compose logs kafka`
- Если образ `apache/kafka:3.8.1` не скачивается, выполните вручную: `docker pull apache/kafka:3.8.1`

### API / ingestion падают с ошибкой БД

- Убедитесь, что `postgres` healthy: `docker compose logs postgres`
- При повреждённом volume: `docker compose down -v` и пересоздайте.

### Не удаётся войти

- Дождитесь старта `api` (он обновляет bcrypt-пароли seed-пользователей).
- Логи: `docker compose logs api`

### Frontend не видит API

- В Docker запросы идут через nginx proxy `/api` → `api:8080`.
- Для локальной разработки: `cd frontend && npm install && npm run dev` (proxy в `vite.config.ts`).

### Grafana без данных

- Убедитесь, что datasource **PostgreSQL** подключён (Provisioning).
- Сгенерируйте события и подождите обновления панелей (refresh 30s).

### Сборка Go падает на `go mod`

- Проверьте доступ в интернет при `docker compose build`.
- Локально: `go mod tidy` в корне проекта.

## Структура репозитория

```
cmd/ingestion, cmd/processor, cmd/api, cmd/generator
internal/config, database, models, repository, rules, auth, kafka, api/handlers
db/init/          — SQL schema + seed
frontend/         — React UI
grafana/          — provisioning dashboards
docker-compose.yml
```

## Лицензия

Учебный проект (дипломный MVP).
