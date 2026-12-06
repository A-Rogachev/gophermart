.DEFAULT_GOAL := help

.PHONY: test help

help:   ## - Выводит список команд
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-30s\033[0m %s\n", $$1, $$2}'

start:  ## Запуск сервера
	go run ./cmd/gophermart/ -r /accrual/ -d someURI
