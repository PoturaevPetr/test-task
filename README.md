# HR — Веб-приложение для отдела кадров

Веб-приложение для управления сотрудниками и отделами компании.

## Стек

| Слой | Технологии |
|------|------------|
| Backend | Go 1.22, Gin, PostgreSQL, pgx, golang-migrate |
| Frontend | Vue 3, Vite |
| Инфраструктура | Docker, docker-compose, nginx |

## Функционал

- CRUD сотрудников (список, создание, редактирование, удаление)
- CRUD отделов
- Привязка сотрудников к отделам
- Валидация форм на frontend и backend
- Миграции БД с демо-данными
- Анимации переходов и модальных окон

## Быстрый запуск (Docker)

```bash
cp .env.example .env
docker compose up --build
```

После запуска (порты по умолчанию, меняются через `FRONTEND_PORT` / `BACKEND_PORT` в `.env`):
- **Frontend:** http://localhost:3000
- **Backend API:** http://localhost:8080/api
- **Health check:** http://localhost:8080/health

Остановка:

```bash
docker compose down
```

Удаление данных БД:

```bash
docker compose down -v
```



## Тесты API

Интеграционные тесты проверяют все CRUD-эндпоинты сотрудников и отделов.

```bash
make test
```

Или вручную (нужен запущенный PostgreSQL):

```bash
# создать тестовую БД
docker compose exec db psql -U hr -d postgres -c "CREATE DATABASE hr_test;"

# запустить тесты
cd backend
TEST_DATABASE_URL=postgres://hr:hr@localhost:5432/hr_test?sslmode=disable go test ./... -v
```

Переменная `TEST_DATABASE_URL` указывает на отдельную БД — тесты не затрагивают рабочие данные.

## API

### Сотрудники

| Метод | Путь | Описание |
|-------|------|----------|
| GET | `/api/employees` | Список сотрудников |
| GET | `/api/employees/:id` | Сотрудник по ID |
| POST | `/api/employees` | Создать сотрудника |
| PUT | `/api/employees/:id` | Обновить сотрудника |
| DELETE | `/api/employees/:id` | Удалить сотрудника |

### Отделы

| Метод | Путь | Описание |
|-------|------|----------|
| GET | `/api/departments` | Список отделов |
| GET | `/api/departments/:id` | Отдел с сотрудниками |
| POST | `/api/departments` | Создать отдел |
| PUT | `/api/departments/:id` | Обновить отдел |
| DELETE | `/api/departments/:id` | Удалить отдел |

### Примеры запросов

```bash
# Список сотрудников
curl http://localhost:8080/api/employees

# Создать сотрудника
curl -X POST http://localhost:8080/api/employees \
  -H "Content-Type: application/json" \
  -d '{"name":"Иванов Иван Иванович","position":"Менеджер","department_ids":[1,3]}'

# Создать отдел
curl -X POST http://localhost:8080/api/departments \
  -H "Content-Type: application/json" \
  -d '{"name":"Отдел маркетинга"}'
```

## Структура проекта

```
.
├── backend/
│   ├── cmd/server/          # Точка входа
│   ├── internal/
│   │   ├── config/          # Конфигурация
│   │   ├── database/        # Миграции
│   │   ├── handlers/        # HTTP-обработчики
│   │   ├── middleware/      # CORS и др.
│   │   ├── models/          # Модели данных
│   │   └── repository/      # Слой БД
│   └── migrations/          # SQL-миграции
├── frontend/
│   └── src/
│       ├── api/             # HTTP-клиент
│       └── components/      # Vue-компоненты
└── docker-compose.yml
```

## Переменные окружения

Все настройки — в корневом `.env` (шаблон: `.env.example`).

| Переменная | По умолчанию | Описание |
|------------|--------------|----------|
| `POSTGRES_DB` | `hr` | Имя базы данных |
| `POSTGRES_USER` | `hr` | Пользователь PostgreSQL |
| `POSTGRES_PASSWORD` | `hr` | Пароль PostgreSQL |
| `POSTGRES_HOST` | `db` (Docker) / `localhost` (локально) | Хост PostgreSQL |
| `POSTGRES_PORT` | `5432` | Порт PostgreSQL |
| `BACKEND_PORT` | `8080` | Порт backend на хосте (Docker) |
| `FRONTEND_PORT` | `3000` | Порт frontend на хосте (Docker) |
| `PORT` | `8080` | Порт backend внутри контейнера / при локальном запуске |
| `FRONTEND_CONTAINER_PORT` | `80` | Порт nginx внутри контейнера frontend |
| `DATABASE_URL` | собирается из `POSTGRES_*` | Полная строка подключения (приоритет над `POSTGRES_*`) |
| `VITE_API_URL` | `/api` | Базовый URL API для frontend (`/api` в Docker, полный URL при `npm run dev`) |
| `VITE_DEV_PORT` | `3000` | Порт dev-сервера Vite |
| `VITE_DEV_PROXY_TARGET` | `http://localhost:8080` | Куда проксировать `/api` при `npm run dev` |
| `CORS_ALLOWED_ORIGINS` | `*` | Разрешённые источники (`*` или список через запятую) |
| `CORS_ALLOWED_METHODS` | `GET, POST, PUT, DELETE, OPTIONS` | Разрешённые HTTP-методы |
| `CORS_ALLOWED_HEADERS` | `Content-Type, Authorization` | Разрешённые заголовки запросов |
