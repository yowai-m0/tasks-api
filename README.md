<div align="center">

# 📝 Tasks API

**REST API для управления списком задач на Go**

![Go](https://img.shields.io/badge/Go-1.22+-00ADD8?style=for-the-badge&logo=go&logoColor=white)
![PostgreSQL](https://img.shields.io/badge/PostgreSQL-4169E1?style=for-the-badge&logo=postgresql&logoColor=white)
![Docker](https://img.shields.io/badge/Docker-2496ED?style=for-the-badge&logo=docker&logoColor=white)
![CI](https://img.shields.io/github/actions/workflow/status/yowai-m0/tasks-api/go.yml?branch=main&style=for-the-badge&logo=githubactions&logoColor=white&label=CI)

Учебный проект, демонстрирующий чистую архитектуру, работу с PostgreSQL,<br>
тестирование, Docker, миграции и CI на GitHub Actions.

[Быстрый старт](#-быстрый-старт) •
[Команды](#-команды-makefile) •
[API](#-api) •
[Тесты](#-тестирование) •
[Структура](#-структура-проекта)

</div>

---

## ✨ Возможности

- 🛡️ **Защита от SQL-инъекций** — параметризованные запросы (`$1`, `$2`)
- ⚡ **Один запрос вместо двух** — `INSERT ... RETURNING` и `UPDATE ... RETURNING` сразу возвращают готовую строку
- 🎯 **Корректный PATCH** — указатели `*string` и `*bool` отличают «поле не прислали» от `false`
- ⏱️ **Таймауты** — `context` с лимитом 3 секунды на каждый запрос к базе (`QueryContext`)
- 🧱 **Clean Architecture** — разделение на слои
- 💻 **Консольный клиент** — для удобного тестирования API
- 🔄 **CI на GitHub Actions** — тесты запускаются автоматически при каждом push и pull request в `main`

## 🛠 Стек технологий

| Категория | Технология |
|:--|:--|
| Язык | Go 1.22+ (`net/http`) |
| База данных | PostgreSQL |
| Драйвер БД | pgx (`database/sql`) |
| Миграции | golang-migrate |
| Инфраструктура | Docker, Docker Compose |
| Тестирование | `testing` + `httptest`, моки для БД |
| CI | GitHub Actions |

## 🚀 Быстрый старт

Самый быстрый способ — Docker. Понадобится только установленный Docker.

**1. Клонируйте репозиторий**

```bash
git clone https://github.com/твой_ник/tasks-api.git
cd tasks-api
```

**2. Запустите базу данных и сервер**

```bash
make up
# или: docker compose up -d --build
```

**3. Примените миграции** (создайте таблицы в базе)

```bash
make migrate-up
```

✅ Готово! Сервер доступен по адресу **http://localhost:8080**

<details>
<summary><b>Запуск без Docker</b></summary>

<br>

1. Скопируйте `.env.example` в `.env`:
   ```bash
   cp .env.example .env
   ```
2. Укажите в `.env` данные для подключения к локальному PostgreSQL.
3. Запустите сервер:
   ```bash
   make run
   ```

</details>

## 🧰 Команды Makefile

| Команда | Действие |
|:--|:--|
| `make up` | Запустить контейнеры в фоне |
| `make rebuild` | ⚠️ Полностью сбросить базу и пересобрать контейнеры |
| `make migrate-up` | Применить миграции БД |
| `make migrate-down` | Откатить последнюю миграцию |
| `make login` | Зайти в консоль базы данных |
| `make test` | Запустить все юнит-тесты |
| `make run-client` | Запустить консольный клиент (без Docker) |

## 📡 API

### Эндпоинты

| Метод | Путь | Описание |
|:--|:--|:--|
| `GET` | `/tasks` | Получить список всех задач |
| `GET` | `/tasks/{id}` | Получить задачу по ID |
| `POST` | `/tasks` | Создать новую задачу |
| `PATCH` | `/tasks/{id}` | Частично обновить задачу (`title` или `done`) |
| `DELETE` | `/tasks/{id}` | Удалить задачу |

### Модель задачи

```json
{
  "id": 1,
  "title": "Купить продукты",
  "done": false,
  "created_at": "2026-11-08T23:02:59.470011Z"
}
```

### Примеры запросов

**Создать задачу:**

```bash
curl -X POST http://localhost:8080/tasks \
  -H "Content-Type: application/json" \
  -d '{"title": "Купить молоко"}'
```

**Обновить только статус:**

```bash
curl -X PATCH http://localhost:8080/tasks/1 \
  -H "Content-Type: application/json" \
  -d '{"done": true}'
```

## 🧪 Тестирование

HTTP-хендлеры покрыты юнит-тестами. В них используется `mockStorage`, реализующий интерфейс `StorageInterface`, поэтому логику хендлеров (валидацию, коды ответов) можно проверять без подключения к реальной базе.

```bash
make test
```

### 🔄 Непрерывная интеграция (CI)

Тесты автоматически запускаются в **GitHub Actions** (workflow `Go CI`, файл `.github/workflows/go.yml`):

- при каждом `push` в ветку `main`
- при каждом `pull request` в `main`

Что делает pipeline:

1. Забирает код (`actions/checkout`)
2. Устанавливает Go 1.27.1 (`actions/setup-go`)
3. Скачивает зависимости (`go mod download`)
4. Запускает все тесты (`go test ./... -v`)

Статус последнего запуска виден по бейджу **CI** в начале README и во вкладке **Actions** репозитория.

## 📂 Структура проекта

```text
tasks-api/
├── .github/workflows/    # CI: автоматический запуск тестов (GitHub Actions)
├── cmd/                  # Точки входа (сервер и консольный клиент)
├── internal/
│   ├── api/              # HTTP-клиент для общения с API
│   ├── handler/          # HTTP-хендлеры, роутинг, валидация
│   ├── storage/          # Работа с базой данных (SQL-запросы)
│   └── models/           # Структуры данных (Task)
├── migrations/           # SQL-файлы миграций
├── Dockerfile
└── docker-compose.yml
```