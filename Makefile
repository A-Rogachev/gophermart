.DEFAULT_GOAL := help

.PHONY: help start db down dbshell migration migrate-back statictest test build

help:   ## - Выводит список команд
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-30s\033[0m %s\n", $$1, $$2}'

start:  ## Запуск сервера
	go run ./cmd/gophermart/ -r http://127.0.0.1:8090/api/orders -d postgres://postgres:password@127.0.0.1:5434/gophermart?sslmode=disable

db:	## Старт контейнера с БД
	sudo docker compose up -d

down: ## Удаление контейнера и тома данных для БД
	sudo docker compose down -v


dbshell: ## Вход в psql контейнера с Postgres
	sudo docker compose exec -it postgres psql -U postgres -d gophermart

migration: ## Создание новой миграции
	migrate create -ext sql -dir ./internal/adapters/repository/postgres/migrations -seq $(NAME)

migrate-back: ## Откат миграций назад на 1
	migrate \
      -path ./internal/adapters/repository/postgres/migrations \
      -database "postgres://postgres:password@127.0.0.1:5434/gophermart?sslmode=disable" \
      down 1

statictest: ## Запуск локальных statictest
	go vet -vettool="$(CURDIR)/.tools/statictest" ./...

test: ## Запуск тестов
	./.tools/gophermarttest \
	  -test.v \
	  -test.run=^TestGophermart$ \
	  -gophermart-binary-path=cmd/gophermart/gophermart \
	  -gophermart-host=localhost \
	  -gophermart-port=8080 \
	  -gophermart-database-uri="postgresql://postgres:password@127.0.0.1:5434/gophermart?sslmode=disable" \
	  -accrual-binary-path=cmd/accrual/accrual_linux_amd64 \
	  -accrual-host=localhost \
	  -accrual-port=8081 \
	  -accrual-database-uri="postgresql://postgres:postgres@localhost/praktikum?sslmode=disable"

build:  ## Компиляция сервера
	go build -o ./cmd/gophermart ./cmd/gophermart/
# DATABASE_DSN=postgres://postgres:password@127.0.0.1:5434/gophermart?sslmode=disable

accrual: ## запуск программы для начисления баллов

	./cmd/accrual/accrual_linux_amd64 -d=postgres://postgres:password@127.0.0.1:5434/gophermart?sslmode=disable -a=:8090

coverage:  ## Проверка покрытия тестами
	go test ./... -coverpkg=./... -coverprofile=coverage.out

coverage_f: ## Более полная информация о покрытии тестами
	go tool cover -func=coverage.out

localtest:  ## Запуск локальных юнит тестов
	go test ./internal/... -v

short-test:  ## Запуск юнит и интеграционных тестов
	@echo "\n| ===============> Running tests in short mode <=============== |\n"
	go test ./internal/... -v --short
	@echo "\n| ===============> All TESTS PASSED <=============== |"
