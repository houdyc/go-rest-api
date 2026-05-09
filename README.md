# go-rest-api

REST API сервис аутентификации и авторизации на базе Go с ролевой системой прав доступа.

## Стек

| Компонент | Технология |
|---|---|
| Язык | Go 1.25 |
| HTTP фреймворк | Gin |
| База данных | PostgreSQL (pgx/v5) |
| Кэш / Сессии | Redis |
| Документация API | OpenAPI 3.0 (Scalar UI) |
| Миграции | golang-migrate |
| Контейнеризация | Docker Compose |

## Возможности

- Регистрация и авторизация пользователей (cookie-based сессии)
- Шифрование паролей через PBKDF2-SHA512
- Сессии через зашифрованные cookie, хранящиеся в Redis
- Ролевая модель с побитовыми масками разрешений
- Поддержка переопределения прав на уровне пользователя (exception / exclusion)
- Управление аккаунтами: создание, обновление, мягкое удаление, восстановление
- Автоматические миграции БД при старте
- Health check эндпоинт (`/health`)
- Интерактивная документация API (`/docs`)

## API

Базовый путь: `/api/v1`

### Auth

| Метод | Путь | Описание |
|---|---|---|
| `POST` | `/auth/register` | Регистрация нового пользователя |
| `POST` | `/auth/login` | Авторизация |
| `POST` | `/auth/logout` | Выход из системы |

### Account

| Метод | Путь | Описание |
|---|---|---|
| `GET` | `/account/list` | Список всех аккаунтов |
| `GET` | `/account/:id` | Получить аккаунт по ID |
| `PATCH` | `/account/:id` | Обновить аккаунт |
| `DELETE` | `/account/:id` | Удалить аккаунт (soft delete) |
| `POST` | `/account/restore/:id` | Восстановить удалённый аккаунт |
| `GET` | `/account/roles` | Список ролей |
| `POST` | `/account/roles` | Создать роль |
| `PATCH` | `/account/roles/:id` | Обновить роль |
| `POST` | `/account/user-roles` | Назначить роль пользователю |
| `DELETE` | `/account/user-roles` | Снять роль с пользователя |

### Permissions

| Метод | Путь | Описание |
|---|---|---|
| `GET` | `/permission/role-permissions/:id` | Права роли |
| `POST` | `/permission/role-permissions/` | Установить права роли |
| `DELETE` | `/permission/role-permissions/` | Удалить права роли |
| `GET` | `/permission/user-permissions/:id` | Индивидуальные права пользователя |
| `POST` | `/permission/user-permissions/` | Установить права пользователя |
| `DELETE` | `/permission/user-permissions/` | Удалить права пользователя |

Документация доступна по адресу: `http://localhost:8080/docs`

## Структура проекта

```
├── cmd/
│   ├── app/main.go                          # Точка входа, инициализация зависимостей
│   └── migration/main.go                   # CLI для управления миграциями
├── internal/
│   ├── database/database.go                # Подключение к PostgreSQL (pgxpool)
│   ├── redis/redis.go                      # Инициализация Redis клиента
│   └── modules/apiv1/
│       ├── auth/                           # Регистрация, логин, логаут
│       ├── account/                        # Управление аккаунтами и ролями
│       └── permission/                     # Управление правами доступа
└── pkg/
    ├── config/config.go                    # Конфигурация из .env
    ├── logger/logger.go                    # Цветной структурированный логгер
    ├── permission/                         # Побитовая система разрешений
    └── utils/utils.go                      # JWT, шифрование, хеширование
```

## Быстрый старт

### 1. Создать Docker сеть

```bash
docker network create rest
```

### 2. Создать `.env` файл

```env
PORT=:8080

POSTGRES_USER=postgres
POSTGRES_PASSWORD=your_strong_password
POSTGRES_DB=go-rest

DATABASE_URL=postgres://postgres:your_strong_password@database:5432/go-rest?sslmode=disable

REDIS_PASSWORD=your_redis_password
REDIS_URL=redis://:your_redis_password@redis:6379/0

JWT_SECRET=your_jwt_secret_key_min_32_chars
FERNET_KEY=your_fernet_key_base64

ENV=production
DEBUG=false
```

### 3. Запустить

```bash
docker compose up -d --build
```

Сервис будет доступен на `http://localhost:8080`.  
Документация API: `http://localhost:8080/docs`.
