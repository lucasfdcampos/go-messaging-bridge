SHELL := /bin/bash

.PHONY: help
help: ## Mostra esta mensagem de ajuda
	@echo 'Uso:'
	@echo '  make [target]'
	@echo ''
	@echo 'Targets:'
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  %-15s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

.PHONY: run
run: ## Executa a aplicação
	@echo "Iniciando aplicação..."
	go run cmd/api/main.go

.PHONY: run-kafka
run-kafka: ## Executa a aplicação com Kafka
	@echo "Iniciando aplicação com Kafka..."
	MESSAGING_TYPE=kafka go run cmd/api/main.go

.PHONY: run-sqs
run-sqs: ## Executa a aplicação com SQS
	@echo "Iniciando aplicação com SQS..."
	MESSAGING_TYPE=sqs go run cmd/api/main.go

.PHONY: build
build: ## Compila a aplicação
	@echo "Compilando aplicação..."
	go build -o bin/api cmd/api/main.go

.PHONY: test
test: ## Executa os testes
	@echo "Executando testes..."
	go test -v -race -coverprofile=coverage.out ./...

.PHONY: test-coverage
test-coverage: test ## Gera relatório de cobertura de testes
	@echo "Gerando relatório de cobertura..."
	go tool cover -html=coverage.out -o coverage.html
	@echo "Relatório gerado em coverage.html"

.PHONY: deps
deps: ## Instala as dependências
	@echo "Instalando dependências..."
	go mod download
	go mod tidy

.PHONY: fmt
fmt: ## Formata o código
	@echo "Formatando código..."
	go fmt ./...

.PHONY: vet
vet: ## Executa go vet
	@echo "Executando go vet..."
	go vet ./...

.PHONY: lint
lint: ## Executa linting (requer golangci-lint)
	@echo "Executando linting..."
	golangci-lint run

.PHONY: clean
clean: ## Remove arquivos compilados
	@echo "Limpando arquivos..."
	rm -rf bin/
	rm -f coverage.out coverage.html

.PHONY: docker-build
docker-build: ## Constrói a imagem Docker
	@echo "Construindo imagem Docker..."
	docker build -t go-messaging-bridge:latest .

.PHONY: docker-run
docker-run: ## Executa a aplicação no Docker
	@echo "Executando aplicação no Docker..."
	docker run -p 8080:8080 --env-file .env go-messaging-bridge:latest

.PHONY: send-event
send-event: ## Envia um evento de teste
	@echo "Enviando evento de teste..."
	curl -X POST http://localhost:8080/api/v1/events \
		-H "Content-Type: application/json" \
		-H "X-Correlation-ID: test-$(shell date +%s)" \
		-d '{"event_type": "test.event", "data": {"message": "Hello from Makefile"}}'

.PHONY: health
health: ## Verifica a saúde da aplicação
	@echo "Verificando saúde da aplicação..."
	curl http://localhost:8080/health

.DEFAULT_GOAL := help
