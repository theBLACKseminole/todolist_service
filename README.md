# TodoList Service

Сервис для управления напоминаниями, построенный на Go с использованием PostgreSQL.

## Архитектура

- **Domain** - бизнес-логика и модели
- **Application** - сервисы и use cases
- **Infrastructure** - репозитории и база данных
- **Interfaces** - HTTP API и обработчики

## Технологии

- Gin (HTTP framework)
- GORM (ORM для PostgreSQL)
- PostgreSQL
- Docker & Docker Compose

## Быстрый запуск с Docker Compose

1. Клонируйте репозиторий
2. Запустите приложение:

```bash
docker-compose up --build
```

Приложение будет доступно по адресу: http://localhost:8080


## API Endpoints

### Напоминания

- `POST /api/v1/reminders/` - Создать напоминание
- `GET /api/v1/reminders/` - Получить все напоминания
- `GET /api/v1/reminders/:id` - Получить напоминание по ID
- `PUT /api/v1/reminders/:id` - Обновить напоминание
- `DELETE /api/v1/reminders/:id` - Удалить напоминание
- `PATCH /api/v1/reminders/:id/complete` - Отметить как выполненное
- `GET /api/v1/reminders/completed` - Получить выполненные напоминания
- `GET /api/v1/reminders/pending` - Получить невыполненные напоминания
- `GET /api/v1/reminders/priority/:priority` - Получить напоминания по приоритету

### Приоритеты

- `low` - Низкий
- `medium` - Средний
- `high` - Высокий
- `critical` - Критический

## Примеры запросов

### Создание напоминания

```bash
curl -X POST http://localhost:8080/api/v1/reminders/ \
  -H "Content-Type: application/json" \
  -d '{
    "message": "Позвонить маме",
    "scheduled_at": "2024-01-15T18:00:00Z",
    "priority": "high"
  }'
```

### Получение всех напоминаний

```bash
curl http://localhost:8080/api/v1/reminders/
```

### Отметить как выполненное

```bash
curl -X PATCH http://localhost:8080/api/v1/reminders/1/complete
```

## Структура проекта

```
todolist_service/
├── internal/
│   ├── domain/           # Доменные модели и интерфейсы
│   ├── application/      # Сервисы и бизнес-логика
│   ├── infrastructure/   # Репозитории и база данных
│   └── interfaces/       # HTTP API
├── main.go              # Точка входа
├── go.mod               # Зависимости Go
├── Dockerfile           # Docker образ
├── docker-compose.yml   # Docker Compose конфигурация
└── README.md           # Документация
```

## Переменные окружения

- `DB_HOST` - Хост базы данных
- `DB_PORT` - Порт базы данных
- `DB_USER` - Пользователь базы данных
- `DB_PASSWORD` - Пароль базы данных
- `DB_NAME` - Имя базы данных
- `PORT` - Порт приложения 