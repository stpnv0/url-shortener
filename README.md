# URL Shortener с аналитикой

Сервис сокращения ссылок на Go с аналитикой переходов, Redis-кэшированием и веб-интерфейсом.

## Возможности

- Создание коротких ссылок (случайных и кастомных)
- Перенаправление по короткому URL
- Аналитика: общее число кликов, статистика по дням/месяцам/User-Agent
- Кэширование популярных ссылок в Redis
- Асинхронная запись кликов через worker pool
- Веб-интерфейс для создания ссылок и просмотра аналитики
- Graceful shutdown с корректной остановкой всех компонентов

## Задание

Реализовать собственный мини-сервис сокращения ссылок (аналог bit.ly). Сервис генерирует короткие адреса, перенаправляет пользователей на оригинальные URL и собирает статистику по переходам: кто перешёл, когда и с какого устройства.

### Реализованные требования

- **POST /shorten** — создание сокращённой ссылки (с опциональным пользовательским алиасом)
- **GET /s/{short_url}** — переход (301 redirect) по короткой ссылке
- **GET /analytics/{short_url}** — аналитика: количество переходов, User-Agent, время, агрегация по дням/месяцам/user-agent
- **Redis-кэширование** популярных ссылок с настраиваемым TTL
- **Кастомные алиасы** — пользователь может задать своё имя для ссылки
- **Веб-интерфейс** — HTML+JS форма для создания ссылок и просмотра аналитики

---
### Используемые пакеты WBF

| Пакет | Назначение |
|-------|-----------|
| `ginext` | HTTP-движок (обёртка над Gin) |
| `zlog` | Логирование (zerolog) |
| `config/cleanenv-port` | Загрузка конфигурации с валидацией |
| `dbpg/pgx-driver` | PostgreSQL-клиент (pgx/v5 + squirrel) |
| `redis` | Redis-клиент с retry и TTL |

---
## Быстрый старт

### Docker Compose (рекомендуется)

```bash
docker-compose up --build
```

Сервис будет доступен по адресу: http://localhost:8080

### Локальный запуск

1. Создайте базу данных:

```bash
createdb shortener
```

2. Настройте `config.yaml` (или задайте переменные окружения)

3. Запустите:

```bash
go run ./cmd/shortener --config config.yaml
```

---

## Конфигурация

Конфигурация загружается из YAML-файла (через флаг `--config` или переменную `CONFIG_PATH`).

```yaml
server:
  host: "0.0.0.0"
  port: 8080
  base_url: "http://localhost:8080"

postgres:
  dsn: "postgres://shortener:shortener@localhost:5432/shortener?sslmode=disable"

redis:
  address: "localhost:6379"
  password: ""
  db: 0
  cache_ttl: "24h"

```

Все параметры можно переопределить через переменные окружения
---
## API

### POST /shorten

Создание короткой ссылки.

**Запрос:**

```json
{
  "url": "https://example.com/very/long/url",
  "custom_alias": "my-link"
}
```

`custom_alias` — опционален (3-20 символов: буквы, цифры, дефис).

**Ответ (201 Created):**

```json
{
  "short_code": "my-link",
  "short_url": "http://localhost:8080/s/my-link"
}
```

**Ошибки:**
- `400` — невалидный URL или алиас
- `409` — алиас уже занят

---

### GET /s/{short_url}

Переход по короткой ссылке. Возвращает HTTP 301 редирект на оригинальный URL.

Клик записывается асинхронно (не блокирует ответ).

**Ошибки:**
- `404` — ссылка не найдена

---

### GET /analytics/{short_url}

Получение аналитики по ссылке.

**Query-параметры:**
- `group_by` — агрегация: `day`, `month`, `user_agent` (опционально)

**Ответ (200 OK):**

```json
{
  "short_code": "my-link",
  "original_url": "https://example.com/very/long/url",
  "total_clicks": 42,
  "clicks": [
    {
      "user_agent": "Mozilla/5.0 ...",
      "ip_address": "1.2.3.4",
      "clicked_at": "2026-02-11T10:30:00Z"
    }
  ],
  "aggregation": [
    { "key": "2026-02-11", "count": 25 },
    { "key": "2026-02-10", "count": 17 }
  ]
}
```

---

### GET /health

Проверка доступности сервиса.

```json
{ "status": "ok" }
```
---
## Структура проекта
```
.
├── cmd/
│   └── shortener/           # точка входа
│       └── main.go
├── internal/
│   ├── app/                 # сборка приложения, wiring, lifecycle
│   ├── cache/               # Redis cache (cache-aside)
│   ├── config/              # конфиг (wbf/config)
│   ├── domain/              # сущности и доменные ошибки
│   ├── handler/             # HTTP handlers + DTO
│   ├── repository/          # доступ к данным (Postgres)
│   ├── router/              # роутинг (ginext)
│   ├── service/             # бизнес-логика, worker pool
│   └── shortgen/            # генерация short code / валидация alias
├── migrations/              # goose migrations
├── web/                     # UI (html/js/css)
├── Dockerfile
├── docker-compose.yml
└── Makefile
```
---
## Структура БД

### links

| Колонка      | Тип         | Описание                |
|--------------|-------------|-------------------------|
| id           | BIGSERIAL   | Primary key             |
| short_code   | VARCHAR(20) | Уникальный короткий код |
| original_url | TEXT        | Оригинальный URL        |
| is_custom    | BOOLEAN     | кастомный ли URL        |
| created_at   | TIMESTAMPTZ | Время создания          |

### clicks

| Колонка    | Тип         | Описание           |
|------------|-------------|--------------------|
| id         | BIGSERIAL   | Primary key        |
| link_id    | BIGINT (FK) | Ссылка на links.id |
| user_agent | TEXT        | User-Agent браузера|
| ip_address | VARCHAR(45) | IP-адрес клиента   |
| clicked_at | TIMESTAMPTZ | Время перехода     |
