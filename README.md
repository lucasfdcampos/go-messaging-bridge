# Go Messaging Bridge

[![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8?style=flat&logo=go)](https://golang.org/doc/go1.21)
[![License](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

Projeto Go focado em **Rastreabilidade (Trackability)** e **Desacoplamento de Mensageria**, implementando padrões de arquitetura limpa com suporte para múltiplos provedores de mensageria (Kafka e AWS SQS).

## 🎯 Características

- **Context & Tracing**: Todas as funções aceitam `context.Context` com suporte a `correlation_id`
- **Strategy Pattern**: Interface `Publisher` com implementações para Kafka e SQS
- **Concorrência**: Utiliza `errgroup` para processamento paralelo de cache e mensageria
- **Cache Layer**: Simulação de ElastiCache/Redis com TTL
- **Logging Estruturado**: Utiliza `slog` nativo do Go 1.21+ com `correlation_id` em todos os logs
- **Injeção de Dependência**: Configuração via variáveis de ambiente
- **Graceful Shutdown**: Encerramento gracioso de recursos

## 📁 Estrutura do Projeto

```
go-messaging-bridge/
├── cmd/
│   └── api/
│       └── main.go              # Entry point da aplicação
├── internal/
│   ├── cache/
│   │   └── repository.go        # Repositório de cache (ElastiCache mock)
│   ├── ctxhelper/
│   │   └── correlation.go       # Helper para correlation_id
│   ├── handler/
│   │   └── event.go             # HTTP handlers
│   ├── publisher/
│   │   ├── publisher.go         # Interface Publisher
│   │   ├── kafka.go             # Implementação Kafka
│   │   └── sqs.go               # Implementação SQS
│   └── service/
│       └── tracker.go           # TrackerService com concorrência
├── pkg/
│   └── logger/
│       └── logger.go            # Logger com slog
├── .env.example                 # Exemplo de configuração
├── .gitignore
├── go.mod
└── README.md
```

## 🚀 Como Executar

### Pré-requisitos

- Go 1.21 ou superior
- (Opcional) Kafka local ou Docker para testes reais

### Instalação

1. Clone o repositório:
```bash
git clone https://github.com/lucasfdcampos/go-messaging-bridge.git
cd go-messaging-bridge
```

2. Copie o arquivo de configuração:
```bash
cp .env.example .env
```

3. Instale as dependências:
```bash
go mod download
```

4. Execute a aplicação:
```bash
# Com Kafka (padrão)
export MESSAGING_TYPE=kafka
go run cmd/api/main.go

# Com SQS (mock)
export MESSAGING_TYPE=sqs
go run cmd/api/main.go
```

A aplicação estará disponível em `http://localhost:8080`

## 📝 Endpoints

### POST /api/v1/events
Envia um evento para tracking (cache + mensageria)

**Request:**
```bash
curl -X POST http://localhost:8080/api/v1/events \
  -H "Content-Type: application/json" \
  -H "X-Correlation-ID: custom-correlation-id" \
  -d '{
    "event_type": "user.created",
    "data": {
      "user_id": "12345",
      "email": "user@example.com",
      "name": "John Doe"
    }
  }'
```

**Response:**
```json
{
  "success": true,
  "message": "Evento processado com sucesso",
  "event_id": "550e8400-e29b-41d4-a716-446655440000",
  "correlation_id": "custom-correlation-id"
}
```

### GET /health
Verifica a saúde da aplicação

**Request:**
```bash
curl http://localhost:8080/health
```

**Response:**
```json
{
  "status": "healthy",
  "timestamp": "2026-02-10T15:04:05Z"
}
```

## 🔧 Configuração

### Variáveis de Ambiente

| Variável | Descrição | Padrão | Valores |
|----------|-----------|--------|---------|
| `MESSAGING_TYPE` | Tipo de mensageria | `kafka` | `kafka`, `sqs` |
| `SERVER_PORT` | Porta do servidor HTTP | `8080` | Qualquer porta |
| `LOG_LEVEL` | Nível de log | `info` | `debug`, `info`, `warn`, `error` |
| `KAFKA_BOOTSTRAP_SERVERS` | Servidores Kafka | `localhost:9092` | Endereço do Kafka |
| `KAFKA_TOPIC` | Tópico Kafka | `events` | Nome do tópico |
| `SQS_QUEUE_URL` | URL da fila SQS | - | URL completa da fila |
| `AWS_REGION` | Região AWS | `us-east-1` | Região AWS |
| `CACHE_ENABLED` | Habilitar cache | `true` | `true`, `false` |
| `CACHE_HOST` | Host do cache | `localhost` | Endereço do Redis |
| `CACHE_PORT` | Porta do cache | `6379` | Porta do Redis |

## 🏗️ Arquitetura

### Fluxo de Processamento

```
HTTP Request → Handler → TrackerService
                              ├─→ CacheRepository (paralelo)
                              └─→ Publisher (paralelo)
                                    ├─→ KafkaPublisher
                                    └─→ SQSPublisher
```

### Componentes Principais

#### 1. Context Helper (`internal/ctxhelper`)
Gerencia o `correlation_id` no contexto:
- `WithCorrelationID()`: Injeta correlation_id
- `GetCorrelationID()`: Extrai correlation_id
- `EnsureCorrelationID()`: Garante existência do correlation_id

#### 2. Logger (`pkg/logger`)
Logger estruturado com slog que automaticamente inclui `correlation_id`:
```go
logger.Info(ctx, "Mensagem", "key", "value")
```

#### 3. Publisher Interface (`internal/publisher`)
Interface para desacoplamento de mensageria:
```go
type Publisher interface {
    Publish(ctx context.Context, topic string, data interface{}) error
    Close() error
}
```

**Implementações:**
- **KafkaPublisher**: Mock com AdminClient que verifica/cria tópicos
- **SQSPublisher**: Mock do AWS SDK v2

#### 4. Cache Repository (`internal/cache`)
Simulação de ElastiCache/Redis com:
- TTL automático
- Limpeza de entradas expiradas
- Thread-safe com `sync.RWMutex`

#### 5. Tracker Service (`internal/service`)
Orquestra o processamento de eventos com `errgroup`:
- Salva no cache (goroutine)
- Publica na mensageria (goroutine)
- Aguarda ambas as operações terminarem

## 🧪 Testando

### Exemplo com Kafka

```bash
# Terminal 1 - Inicie a aplicação
export MESSAGING_TYPE=kafka
export KAFKA_TOPIC=events
go run cmd/api/main.go

# Terminal 2 - Envie um evento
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

### Exemplo com SQS

```bash
# Terminal 1 - Inicie a aplicação
export MESSAGING_TYPE=sqs
export SQS_QUEUE_URL=https://sqs.us-east-1.amazonaws.com/123456789/my-queue
go run cmd/api/main.go

# Terminal 2 - Envie um evento
curl -X POST http://localhost:8080/api/v1/events \
  -H "Content-Type: application/json" \
  -d '{
    "event_type": "payment.processed",
    "data": {
      "payment_id": "PAY-001",
      "status": "approved"
    }
  }'
```

## 📊 Logs

Os logs são estruturados em JSON com `correlation_id`:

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

## 🎓 Conceitos Implementados

### 1. **Rastreabilidade (Trackability)**
- Correlation ID propagado em todo o fluxo
- Logs estruturados com contexto completo
- Rastreamento de eventos de ponta a ponta

### 2. **Desacoplamento**
- Interface Publisher permite trocar implementação sem modificar código
- Injeção de dependência via configuração
- Separação clara de responsabilidades

### 3. **Concorrência**
- `errgroup` para paralelização segura
- Cache e mensageria processados simultaneamente
- Tratamento de erros em operações paralelas

### 4. **Resiliência**
- Graceful shutdown
- Timeouts configurados
- Tratamento de erros em todas as camadas

## 🔄 ElastiCache - Como Funciona

O ElastiCache é um serviço gerenciado da AWS que fornece Redis ou Memcached. Neste projeto:

1. **Simulação**: `MockElastiCacheClient` simula o comportamento do Redis
2. **TTL**: Cada entrada tem tempo de expiração automático
3. **Cleanup**: Thread em background remove entradas expiradas
4. **Thread-Safety**: Utiliza `sync.RWMutex` para acesso concorrente

Em produção, você conectaria ao ElastiCache real:
```go
import "github.com/go-redis/redis/v8"

client := redis.NewClient(&redis.Options{
    Addr: "my-elasticache-endpoint:6379",
})
```

## 📚 Dependências

- `github.com/google/uuid` - Geração de UUIDs
- `golang.org/x/sync/errgroup` - Gerenciamento de goroutines
- `log/slog` - Logging estruturado (nativo Go 1.21+)

## 🤝 Contribuindo

Contribuições são bem-vindas! Sinta-se à vontade para abrir issues ou pull requests.

## 📄 Licença

Este projeto está sob a licença MIT. Veja o arquivo [LICENSE](LICENSE) para mais detalhes.

## 👤 Autor

**Lucas Campos**
- GitHub: [@lucasfdcampos](https://github.com/lucasfdcampos)

---

⭐ Se este projeto foi útil, considere dar uma estrela no GitHub!
