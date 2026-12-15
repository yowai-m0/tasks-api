include .env
export
.PHONY: run run-client build test fmt migrate-up migrate-down login rebuild up

# Запуск сервера
run:
	@go run ./cmd/server

# Запуск клиента
run-client:
	@go run ./cmd/client

# Сбор бинарника
build:
	@go build -o tasks-api ./cmd/server

# Запуск тестов
test:
	@go test ./... -v

# Форматирование кода
fmt:
	@gofmt -w .

# Применение миграций (создание таблиц)
migrate-up:
	@migrate -path ./migrations -database "postgres://${DB_USER}:${DB_PASSWORD}@localhost:${DB_PORT}/${DB_NAME}?sslmode=disable" up

# Сброс таблицы
migrate-down:
	@migrate -path ./migrations -database "postgres://${DB_USER}:${DB_PASSWORD}@localhost:${DB_PORT}/${DB_NAME}?sslmode=disable" down 1

# Вход в консоль базы данных
login:
	docker compose exec db psql -U ${DB_USER} -d ${DB_NAME}

# Полный сброс Docker и пересборка
delete-rebuild:
	@docker compose down -v
	@docker compose up --build 

# Пересборка образа
rebuild:
	@docker compose up -d --build

# Запуск Docker в фоне
up:
	@docker compose up -d

# Остановка докера
down:
	@docker compose down