.PHONY: run build test fmt

# Запуск сервера
run:
	@go run ./cmd/server

# Сбор бинарника
build:
	@go build -o tasks-api ./cmd/server

# Запуск тестов
test:
	@go test ./... -v

# Форматирование кода
fmt:
	@gofmt -w .