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
	@migrate -path ./migrations -database "postgres://alim:alim03@localhost:5434/tasksApi?sslmode=disable" up

# Сброс таблицы
migrate-down:
	@migrate -path ./migrations -database "postgres://alim:alim03@localhost:5434/tasksApi?sslmode=disable" down 1

# Вход в консоль базы данных
login:
	docker compose exec db psql -U alim -d tasksApi

# Полный сброс Docker и пересборка
rebuild:
	@docker compose down -v
	@docker compose up --build 

# Запуск Docker в фоне
up:
	@docker compose up -d