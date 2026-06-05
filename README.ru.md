# Event Monitoring System

[English version](README.md)

Полноценная система мониторинга событий для сбора инфраструктурных уведомлений, обработки их по настраиваемым правилам и превращения критичных сигналов в отслеживаемые инциденты.

Проект разработан как дипломный MVP и оформлен как портфолио-пример распределенной системы: микросервисы на Go, PostgreSQL, Kafka, React, Grafana, JWT-аутентификация, ролевая модель доступа, аудит действий и запуск через Docker Compose.

## Ключевые Возможности

- API приема событий с валидацией и публикацией в Kafka
- Kafka-processor для анализа событий по настраиваемым правилам
- Создание инцидентов и управление их жизненным циклом
- История действий и audit log для важных операций
- React-интерфейс для событий, инцидентов, правил, отчетов и администрирования
- Автоматически provisioned Grafana dashboard
- Демо-пользователи с ролями admin, operator и analyst
- Локальный запуск всей системы одной командой через Docker Compose

## Архитектура

```text
event-generator -> event-ingestion -> PostgreSQL
                         |
                         v
                       Kafka
                         |
                         v
                  event-processor -> PostgreSQL
                         |
                         v
React frontend -> api-service -> PostgreSQL
Grafana ----------------> PostgreSQL
```

## Технологический Стек

| Область | Технологии |
| --- | --- |
| Backend | Go 1.22, Chi, pgx, kafka-go, JWT |
| Frontend | React 18, Vite, TypeScript |
| Данные | PostgreSQL 16 |
| Очередь событий | Apache Kafka 3.8 в режиме KRaft |
| Аналитика | Grafana 10 |
| Запуск | Docker, Docker Compose |

## Сервисы

| Сервис | Назначение | Порт |
| --- | --- | --- |
| `postgres` | База данных приложения | `5432` |
| `kafka` | Поток событий | `9092` |
| `event-ingestion` | Прием и публикация событий | `8081` |
| `event-processor` | Обработка событий и создание инцидентов | внутренний |
| `api` | REST API для frontend | `8080` |
| `frontend` | React SPA через nginx | `3000` |
| `grafana` | Аналитический dashboard | `3002` |
| `event-generator` | Генератор демо-событий | внутренний |

## Быстрый Старт

### Требования

- Docker Desktop или Docker Engine с Docker Compose v2
- Минимум 4 GB свободной RAM для Kafka и сборки образов

### Запуск

```bash
docker compose up --build -d
```

Первый запуск может занять несколько минут: Docker собирает Go-сервисы и frontend-образ.

Проверить контейнеры:

```bash
docker compose ps
```

Остановить систему:

```bash
docker compose down
```

Остановить систему и удалить демо-данные:

```bash
docker compose down -v
```

## Локальные URL

| Компонент | URL |
| --- | --- |
| Frontend | http://localhost:3000 |
| API | http://localhost:8080 |
| Event ingestion | http://localhost:8081 |
| Grafana | http://localhost:3002 |

## Демо-Аккаунты

| Роль | Email | Пароль |
| --- | --- | --- |
| Admin | `admin@example.com` | `admin123` |
| Operator | `operator@example.com` | `operator123` |
| Analyst | `analyst@example.com` | `analyst123` |

Демо-доступ к Grafana: `admin` / `grafana`.

## Демонстрационный Сценарий

1. Запустите стек командой `docker compose up --build -d`.
2. Дождитесь healthy-статуса у `postgres` и `kafka`.
3. Откройте http://localhost:3000 и войдите под `admin@example.com`.
4. На dashboard проверьте сводку по событиям и инцидентам.
5. На странице событий изучите входящие демо-события и JSON payload.
6. На странице инцидентов измените статус и проверьте историю действий.
7. Откройте правила анализа в admin-интерфейсе.
8. Подождите, пока `event-generator` отправит новые события.
9. Откройте Grafana по адресу http://localhost:3002 и посмотрите подготовленный dashboard.

## Обзор API

Базовый URL:

```text
http://localhost:8080
```

Авторизация:

```http
POST /api/v1/auth/login
Content-Type: application/json

{"email":"admin@example.com","password":"admin123"}
```

Полученный token передается так:

```http
Authorization: Bearer <token>
```

Основные endpoints:

| Endpoint | Назначение |
| --- | --- |
| `GET /api/v1/dashboard` | Агрегированные метрики dashboard |
| `GET /api/v1/events` | Поиск и фильтрация событий |
| `GET /api/v1/events/{id}` | Детали события |
| `GET /api/v1/incidents` | Поиск и фильтрация инцидентов |
| `GET /api/v1/incidents/{id}` | Детали инцидента |
| `PATCH /api/v1/incidents/{id}/status` | Изменение статуса инцидента |
| `GET /api/v1/incidents/{id}/audit` | История действий по инциденту |
| `GET /api/v1/rules` | Список правил анализа |
| `POST /api/v1/rules` | Создание правила от имени admin |
| `PUT /api/v1/rules/{id}` | Обновление правила от имени admin |
| `GET /api/v1/audit` | Общий audit log от имени admin |
| `POST /api/v1/events` на порту `8081` | Прием внешнего события |

## Структура Репозитория

```text
cmd/
  api/          REST API service
  generator/    генератор демо-событий
  ingestion/    сервис приема событий
  processor/    Kafka event processor
internal/
  api/          HTTP handlers
  auth/         JWT, хеширование паролей, demo users
  config/       конфигурация окружения
  database/     подключение к PostgreSQL
  kafka/        producer и consumer helpers
  models/       доменные модели
  repository/   слой доступа к данным
  rules/        rule evaluation engine
db/init/        schema и seed data
frontend/       React и Vite приложение
grafana/        datasource и dashboards
```

## Разработка

Проверить backend:

```bash
go test ./...
```

Собрать frontend:

```bash
cd frontend
npm install
npm run build
```

## Конфигурация

Для локальных переопределений скопируйте `.env.example` в `.env`. Файл `.env` намеренно исключен из репозитория, чтобы локальные секреты не попадали в GitHub.

Для любого не demo-развертывания необходимо поменять `JWT_SECRET`, учетные данные PostgreSQL и учетные данные Grafana.

## Для Портфолио

Этот репозиторий демонстрирует:

- проектирование небольшой распределенной monitoring-архитектуры
- реализацию границ сервисов на Go
- интеграцию Kafka и PostgreSQL в Dockerized-окружении
- разработку операционного UI на React и TypeScript
- хранение observability-конфигурации как кода
- оформление runnable full-stack проекта для ревью

## Лицензия

Учебный портфолио-проект.
