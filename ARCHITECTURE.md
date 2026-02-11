# Arquitetura do Sistema - Go Messaging Bridge

## Visão Geral

Este documento descreve a arquitetura do sistema Go Messaging Bridge, suas decisões de design e fluxos de processamento.

## Diagrama de Arquitetura

```
┌─────────────────────────────────────────────────────────────────┐
│                         Client Application                       │
└──────────────────────────┬──────────────────────────────────────┘
                           │ HTTP Request
                           │ X-Correlation-ID (optional)
                           ▼
┌─────────────────────────────────────────────────────────────────┐
│                        HTTP Handler Layer                        │
│  ┌─────────────────────────────────────────────────────────┐   │
│  │  EventHandler                                             │   │
│  │  - Valida requisição                                      │   │
│  │  - Injeta/extrai correlation_id                          │   │
│  │  - Cria EventPayload                                      │   │
│  └─────────────────────────────────────────────────────────┘   │
└──────────────────────────┬──────────────────────────────────────┘
                           │
                           ▼
┌─────────────────────────────────────────────────────────────────┐
│                       Service Layer                              │
│  ┌─────────────────────────────────────────────────────────┐   │
│  │  TrackerService                                          │   │
│  │  ┌──────────────────────────────────────────────────┐  │   │
│  │  │  TrackEvent(ctx, payload)                         │  │   │
│  │  │                                                    │  │   │
│  │  │  errgroup.Group ─┐                                │  │   │
│  │  │                  ├─► Goroutine 1: Cache          │  │   │
│  │  │                  └─► Goroutine 2: Publisher      │  │   │
│  │  └──────────────────────────────────────────────────┘  │   │
│  └─────────────────────────────────────────────────────────┘   │
└──────────────┬────────────────────────────┬─────────────────────┘
               │                            │
               ▼                            ▼
┌──────────────────────────┐    ┌───────────────────────────────┐
│   Cache Layer            │    │   Publisher Layer              │
│  ┌──────────────────┐   │    │  ┌───────────────────────┐    │
│  │ CacheRepository  │   │    │  │ Publisher Interface   │    │
│  │                  │   │    │  │                       │    │
│  │ - Set()          │   │    │  │ ┌─────────────────┐ │    │
│  │ - Get()          │   │    │  │ │ KafkaPublisher  │ │    │
│  │ - Delete()       │   │    │  │ │ - AdminClient   │ │    │
│  └──────────────────┘   │    │  │ │ - Topic Check   │ │    │
│          │               │    │  │ └─────────────────┘ │    │
│          ▼               │    │  │                       │    │
│  ┌──────────────────┐   │    │  │ ┌─────────────────┐ │    │
│  │ ElastiCache      │   │    │  │ │ SQSPublisher    │ │    │
│  │ (Mock)           │   │    │  │ │ - SQS Client    │ │    │
│  │ - TTL            │   │    │  │ │ - Queue URL     │ │    │
│  │ - Expiration     │   │    │  │ └─────────────────┘ │    │
│  └──────────────────┘   │    │  └───────────────────────┘    │
└──────────────────────────┘    └───────────────────────────────┘
```

## Camadas da Aplicação

### 1. HTTP Handler Layer
**Responsabilidade**: Interface com o mundo externo

- Recebe requisições HTTP
- Valida payloads
- Gerencia correlation_id (extrai do header ou cria novo)
- Converte DTOs em domain objects
- Retorna respostas padronizadas

**Componentes**:
- `EventHandler`: Gerencia endpoints de eventos
- `HandleTrackEvent`: Endpoint principal para tracking
- `HandleHealth`: Healthcheck

### 2. Service Layer
**Responsabilidade**: Lógica de negócio e orquestração

- Orquestra operações entre cache e publisher
- Implementa processamento concorrente
- Gerencia ciclo de vida de eventos
- Propaga contexto e correlation_id

**Componentes**:
- `TrackerService`: Serviço principal de tracking
- Usa `errgroup` para concorrência

### 3. Publisher Layer
**Responsabilidade**: Abstração de mensageria

- Define interface comum para publishers
- Implementa Strategy Pattern
- Gerencia conexões com brokers
- Serializa e envia mensagens

**Implementações**:
- `KafkaPublisher`: Com AdminClient mock para criação de tópicos
- `SQSPublisher`: Com cliente AWS SDK mock

### 4. Cache Layer
**Responsabilidade**: Persistência temporária

- Abstração de cache distribuído
- TTL automático
- Thread-safe operations
- Simulação de ElastiCache/Redis

**Componentes**:
- `CacheRepository`: Interface principal
- `MockElastiCacheClient`: Simulação com cleanup automático

## Fluxos de Processamento

### Fluxo Principal de Evento

```
1. Cliente envia POST /api/v1/events
   ↓
2. EventHandler recebe requisição
   - Extrai/cria correlation_id
   - Valida payload
   ↓
3. Cria EventPayload com UUID
   ↓
4. TrackerService.TrackEvent(ctx, payload)
   ↓
5. errgroup inicia 2 goroutines paralelas:
   ├─► Goroutine 1: CacheRepository.Set()
   │   - Serializa para JSON
   │   - Salva com TTL
   │   - Log de sucesso
   │
   └─► Goroutine 2: Publisher.Publish()
       - Verifica tópico (Kafka)
       - Serializa para JSON
       - Envia mensagem
       - Log de sucesso
   ↓
6. errgroup.Wait() aguarda ambas as goroutines
   ↓
7. Retorna sucesso ou erro ao cliente
```

### Fluxo de Correlation ID

```
1. Requisição HTTP
   ↓
2. EventHandler extrai header X-Correlation-ID
   - Se existe: usa o fornecido
   - Se não: gera novo UUID
   ↓
3. WithCorrelationID(ctx, id) injeta no contexto
   ↓
4. Propaga através de todas as camadas
   ↓
5. Logger extrai automaticamente via GetCorrelationID(ctx)
   ↓
6. Logs incluem correlation_id
```

## Padrões de Design Utilizados

### 1. Strategy Pattern
**Onde**: Publisher Interface
**Por quê**: Permite trocar implementação (Kafka ↔ SQS) sem modificar código

```go
type Publisher interface {
    Publish(ctx context.Context, topic string, data interface{}) error
    Close() error
}
```

### 2. Repository Pattern
**Onde**: CacheRepository
**Por quê**: Abstrai persistência, facilita testes e manutenção

```go
type CacheRepository struct {
    client CacheClient
    // ...
}
```

### 3. Dependency Injection
**Onde**: Main.go
**Por quê**: Desacopla componentes, facilita configuração e testes

```go
trackerService := service.NewTrackerService(publisher, cache, topic)
```

### 4. Context Propagation
**Onde**: Todas as funções
**Por quê**: Rastreabilidade, cancelamento, timeouts

```go
func TrackEvent(ctx context.Context, payload EventPayload) error
```

## Decisões Arquiteturais

### 1. Por que errgroup?
- **Benefício**: Gerenciamento automático de goroutines
- **Benefício**: Propagação de erros
- **Benefício**: Cancelamento em cadeia
- **Trade-off**: Leve overhead vs simplicidade

### 2. Por que Interface para Publisher?
- **Benefício**: Testabilidade (mocks)
- **Benefício**: Flexibilidade (adicionar novos publishers)
- **Benefício**: Substituição em runtime via config
- **Trade-off**: Indireção vs extensibilidade

### 3. Por que Mock de ElastiCache?
- **Benefício**: Desenvolvimento local sem infraestrutura
- **Benefício**: Testes rápidos
- **Benefício**: Demonstração de comportamento
- **Produção**: Trocar por cliente Redis real

### 4. Por que slog?
- **Benefício**: Nativo do Go 1.21+
- **Benefício**: Performance superior
- **Benefício**: Estruturação automática
- **Benefício**: Fácil integração com observabilidade

## Escalabilidade

### Horizontal Scaling
- **Stateless**: Aplicação não mantém estado
- **Load Balancer**: Múltiplas instâncias podem rodar
- **Shared Cache**: ElastiCache compartilhado entre instâncias

### Vertical Scaling
- **Concorrência**: errgroup permite paralelização
- **Go Routines**: Leves e eficientes
- **Connection Pooling**: Reutilização de conexões

## Observabilidade

### Logs Estruturados
```json
{
  "time": "2026-02-10T15:04:05Z",
  "level": "INFO",
  "msg": "Evento processado",
  "correlation_id": "abc-123",
  "event_id": "evt-456",
  "event_type": "user.created"
}
```

### Métricas Potenciais
- Latência de processamento
- Taxa de erro cache vs publisher
- Throughput de eventos
- Utilização de goroutines

### Tracing
- Correlation ID em todos os logs
- Propagação através de headers HTTP
- Rastreamento de ponta a ponta

## Resiliência

### Timeouts
- HTTP Server: 10s read, 10s write, 120s idle
- Graceful Shutdown: 30s timeout

### Error Handling
- Erros de cache não bloqueiam publisher
- Erros de publisher não bloqueiam cache
- errgroup captura primeiro erro

### Graceful Shutdown
1. Captura SIGTERM/SIGINT
2. Para de aceitar novas conexões
3. Finaliza requisições em andamento
4. Fecha recursos (publisher, cache)
5. Exit

## Próximos Passos

### Melhorias Futuras
1. Retry logic com exponential backoff
2. Circuit breaker para serviços externos
3. Métricas com Prometheus
4. Tracing distribuído com OpenTelemetry
5. Health checks detalhados (cache, publisher)
6. Rate limiting
7. Autenticação/Autorização
8. Compressão de mensagens grandes
9. Dead letter queue para mensagens falhadas
10. Testes de integração e carga

---

**Versão**: 1.0.0  
**Última Atualização**: 10 de Fevereiro de 2026
