.PHONY: test build up down

# Запустить все тесты (и моки, и интеграционные)
test:
	go test ./... -v

# Собрать и запустить проект в Docker
up:
	docker-compose up --build -d

# Остановить проект
down:
	docker-compose down

# Проверить покрытие тестами
cover:
	go test -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out
# Полная очистка: стоп контейнеров и удаление данных базы
clean:
	docker-compose down -v