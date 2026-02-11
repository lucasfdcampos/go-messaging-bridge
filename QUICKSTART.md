# Guia de Início Rápido - Go Messaging Bridge

Este guia vai te ajudar a colocar o projeto no ar em menos de 5 minutos!

## 🚀 Opção 1: Execução Local (Simples)

### Passo 1: Clone e Configure

```bash
# Clone o repositório
git clone https://github.com/lucasfdcampos/go-messaging-bridge.git
cd go-messaging-bridge

# Copie o arquivo de configuração
cp .env.example .env
```

### Passo 2: Instale Dependências

```bash
go mod download
```

### Passo 3: Execute a Aplicação

```bash
# Com Kafka (mock)
export MESSAGING_TYPE=kafka
go run cmd/api/main.go

# OU com SQS (mock)
export MESSAGING_TYPE=sqs
go run cmd/api/main.go
```

### Passo 4: Teste!

Em outro terminal:

```bash
# Verifique a saúde
curl http://localhost:8080/health

# Envie um evento de teste
curl -X POST http://localhost:8080/api/v1/events \
  -H "Content-Type: application/json" \
  -d '{
    "event_type": "user.created",
    "data": {
      "user_id": "12345",
      "email": "test@example.com"
    }
  }'
```

**Pronto! 🎉** Você verá logs estruturados com `correlation_id` no console.

---

## 🐳 Opção 2: Docker Compose (Completo com Kafka Real)

Esta opção sobe Kafka, Redis e a aplicação!

### Passo 1: Configure

```bash
# Clone o repositório
git clone https://github.com/lucasfdcampos/go-messaging-bridge.git
cd go-messaging-bridge

# Copie o arquivo de configuração
cp .env.example .env

# Edite .env se necessário
# MESSAGING_TYPE=kafka (já é o padrão)
```

### Passo 2: Suba os Containers

```bash
docker-compose up -d
```

Isso vai iniciar:
- ✅ Aplicação Go (porta 8080)
- ✅ Kafka (porta 9092)
- ✅ Zookeeper (porta 2181)
- ✅ Redis (porta 6379)

### Passo 3: Verifique os Logs

```bash
# Ver logs da aplicação
docker-compose logs -f app

# Ver logs de todos os serviços
docker-compose logs -f
```

### Passo 4: Teste!

```bash
# Health check
curl http://localhost:8080/health

# Envie um evento
curl -X POST http://localhost:8080/api/v1/events \
  -H "Content-Type: application/json" \
  -d '{
    "event_type": "order.created",
    "data": {
      "order_id": "ORD-001",
      "amount": 99.90
    }
  }'
```

### Passo 5: Cleanup

```bash
# Parar containers
docker-compose down

# Parar e remover volumes
docker-compose down -v
```

---

## 🧪 Opção 3: Usar o Script de Testes

Temos um script pronto que testa vários cenários!

```bash
# Certifique-se que a aplicação está rodando
go run cmd/api/main.go

# Em outro terminal, execute o script
./scripts/test_api.sh
```

O script vai testar:
- ✅ Health check
- ✅ Criação de usuário
- ✅ Criação de pedido
- ✅ Processamento de pagamento
- ✅ Validação de erros
- ✅ Teste de carga (10 eventos simultâneos)

---

## 📊 Verificando os Logs

Os logs são estruturados em JSON com `correlation_id`:

```bash
# Se executando localmente
go run cmd/api/main.go 2>&1 | jq .

# Se executando com Docker
docker-compose logs -f app | jq .
```

Exemplo de log:

```json
{
  "time": "2026-02-10T15:04:05.000000Z",
  "level": "INFO",
  "msg": "Evento processado com sucesso",
  "correlation_id": "550e8400-e29b-41d4-a716-446655440000",
  "event_id": "evt-12345",
  "event_type": "user.created"
}
```

---

## 🎯 Próximos Passos

### 1. Teste com Diferentes Tipos de Mensageria

```bash
# Kafka
export MESSAGING_TYPE=kafka
go run cmd/api/main.go

# SQS
export MESSAGING_TYPE=sqs
go run cmd/api/main.go
```

### 2. Experimente com Correlation IDs Customizados

```bash
curl -X POST http://localhost:8080/api/v1/events \
  -H "Content-Type: application/json" \
  -H "X-Correlation-ID: meu-id-customizado-123" \
  -d '{
    "event_type": "test",
    "data": {"message": "teste"}
  }'
```

Procure por `meu-id-customizado-123` nos logs!

### 3. Veja Mais Exemplos

Confira o arquivo [EXAMPLES.md](EXAMPLES.md) para mais exemplos de requisições.

### 4. Entenda a Arquitetura

Leia o [ARCHITECTURE.md](ARCHITECTURE.md) para entender como tudo funciona.

---

## 🔧 Configurações Úteis

### Mudar a Porta do Servidor

```bash
export SERVER_PORT=3000
go run cmd/api/main.go
```

### Alterar Nível de Log

```bash
export LOG_LEVEL=debug
go run cmd/api/main.go
```

Opções: `debug`, `info`, `warn`, `error`

### Desabilitar Cache

```bash
export CACHE_ENABLED=false
go run cmd/api/main.go
```

---

## 🐛 Troubleshooting

### Porta 8080 já está em uso?

```bash
# Descubra o processo
lsof -i :8080

# Ou use outra porta
export SERVER_PORT=8081
go run cmd/api/main.go
```

### Docker Compose não sobe?

```bash
# Verifique se há containers conflitantes
docker ps -a

# Limpe containers antigos
docker-compose down -v

# Suba novamente
docker-compose up -d
```

### Logs não aparecem formatados?

Instale o `jq`:

```bash
# Ubuntu/Debian
sudo apt-get install jq

# MacOS
brew install jq

# Use:
go run cmd/api/main.go 2>&1 | jq .
```

---

## 📚 Recursos Adicionais

- **README.md**: Documentação completa
- **ARCHITECTURE.md**: Detalhes da arquitetura
- **EXAMPLES.md**: Mais exemplos de requisições
- **Makefile**: Comandos úteis (`make help`)

---

## ✨ Dicas Rápidas

### Usando o Makefile

```bash
# Ver todos os comandos disponíveis
make help

# Rodar com Kafka
make run-kafka

# Rodar com SQS
make run-sqs

# Compilar
make build

# Executar binário
./bin/api

# Enviar evento de teste
make send-event

# Health check
make health
```

### Testando Performance

```bash
# Instale o Apache Bench
sudo apt-get install apache2-utils

# Crie arquivo de payload
echo '{"event_type":"load.test","data":{"test":"performance"}}' > event.json

# Execute teste de carga
ab -n 1000 -c 10 -p event.json -T application/json http://localhost:8080/api/v1/events
```

---

## 🎉 Pronto!

Agora você tem uma aplicação Go completa rodando com:
- ✅ Rastreabilidade (Correlation ID)
- ✅ Desacoplamento (Strategy Pattern)
- ✅ Concorrência (errgroup)
- ✅ Cache (ElastiCache mock)
- ✅ Mensageria (Kafka/SQS)
- ✅ Logging Estruturado (slog)

**Divirta-se explorando o código! 🚀**
