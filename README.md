**Task Manager**

REST API для управления задачами.

Pet-проект для практики backend-разработки на Go.

**Стек**

- Go
- Gorilla Mux
- PostgreSQL
- database/sql + pgx
- Docker + Docker Compose

**Запуск**

Запустить приложение вместе с PostgreSQL и миграциями:
docker compose up --build

API будет доступен по адресу:
http://localhost:9091

**API**

| Метод | Endpoint | Описание |
|:------|:---------|:---------|
| `POST` | `/tasks` | Создать задачу |
| `GET` | `/tasks` | Получить список задач |
| `GET` | `/tasks/{id}` | Получить задачу по ID |
| `PATCH` | `/tasks/{id}` | Выполнить или отменить выполнение задачи |
| `DELETE` | `/tasks/{id}` | Удалить задачу |

**Фильтрация**
Для получения только невыполненных задач:

GET /tasks?completed=false
PATCH /tasks/{id}

Выполнить задачу:

{
  "complete": true
}

Отменить выполнение:

{
  "complete": false
}

Структура проекта

cmd/server/      — точка входа приложения
db/              — подключение к PostgreSQL
http/            — HTTP handlers, DTO и routing
migrations/      — SQL-миграции
repository/      — работа с PostgreSQL
todo/            — доменная модель задачи