# Exemplos de Requisições - Go Messaging Bridge

## Health Check

```bash
curl http://localhost:8080/health
```

## Enviar Evento Básico

```bash
curl -X POST http://localhost:8080/api/v1/events \
  -H "Content-Type: application/json" \
  -d '{
    "event_type": "test.event",
    "data": {
      "message": "Hello World"
    }
  }'
```

## Enviar Evento com Correlation ID Customizado

```bash
curl -X POST http://localhost:8080/api/v1/events \
  -H "Content-Type: application/json" \
  -H "X-Correlation-ID: my-custom-correlation-id-123" \
  -d '{
    "event_type": "user.created",
    "data": {
      "user_id": "12345",
      "email": "john.doe@example.com",
      "name": "John Doe"
    }
  }'
```

## Evento de Criação de Usuário

```bash
curl -X POST http://localhost:8080/api/v1/events \
  -H "Content-Type: application/json" \
  -d '{
    "event_type": "user.created",
    "data": {
      "user_id": "user-12345",
      "email": "maria.silva@example.com",
      "name": "Maria Silva",
      "role": "customer",
      "created_at": "2026-02-10T15:04:05Z"
    }
  }'
```

## Evento de Criação de Pedido

```bash
curl -X POST http://localhost:8080/api/v1/events \
  -H "Content-Type: application/json" \
  -d '{
    "event_type": "order.created",
    "data": {
      "order_id": "ORD-001",
      "customer_id": "CUST-12345",
      "amount": 299.90,
      "currency": "BRL",
      "status": "pending",
      "items": [
        {
          "product_id": "PROD-001",
          "name": "Notebook",
          "quantity": 1,
          "price": 299.90
        }
      ],
      "shipping_address": {
        "street": "Av. Paulista, 1000",
        "city": "São Paulo",
        "state": "SP",
        "zip_code": "01310-100"
      }
    }
  }'
```

## Evento de Pagamento Processado

```bash
curl -X POST http://localhost:8080/api/v1/events \
  -H "Content-Type: application/json" \
  -d '{
    "event_type": "payment.processed",
    "data": {
      "payment_id": "PAY-001",
      "order_id": "ORD-001",
      "status": "approved",
      "amount": 299.90,
      "currency": "BRL",
      "payment_method": "credit_card",
      "card_last_digits": "1234",
      "installments": 3,
      "processed_at": "2026-02-10T15:10:30Z",
      "authorization_code": "AUTH-123456"
    }
  }'
```

## Evento de Envio de Email

```bash
curl -X POST http://localhost:8080/api/v1/events \
  -H "Content-Type: application/json" \
  -d '{
    "event_type": "email.sent",
    "data": {
      "email_id": "EMAIL-001",
      "recipient": "customer@example.com",
      "subject": "Confirmação de Pedido",
      "template": "order_confirmation",
      "sent_at": "2026-02-10T15:15:00Z",
      "status": "delivered"
    }
  }'
```

## Evento de Atualização de Estoque

```bash
curl -X POST http://localhost:8080/api/v1/events \
  -H "Content-Type: application/json" \
  -d '{
    "event_type": "inventory.updated",
    "data": {
      "product_id": "PROD-001",
      "sku": "NBK-001",
      "warehouse_id": "WH-SP-01",
      "quantity_before": 100,
      "quantity_after": 99,
      "operation": "sale",
      "updated_at": "2026-02-10T15:05:00Z"
    }
  }'
```

## Evento de Login de Usuário

```bash
curl -X POST http://localhost:8080/api/v1/events \
  -H "Content-Type: application/json" \
  -d '{
    "event_type": "user.login",
    "data": {
      "user_id": "user-12345",
      "email": "user@example.com",
      "ip_address": "192.168.1.100",
      "user_agent": "Mozilla/5.0 (Windows NT 10.0; Win64; x64)",
      "login_method": "password",
      "success": true,
      "timestamp": "2026-02-10T14:30:00Z"
    }
  }'
```

## Evento de Erro na Aplicação

```bash
curl -X POST http://localhost:8080/api/v1/events \
  -H "Content-Type: application/json" \
  -d '{
    "event_type": "application.error",
    "data": {
      "error_id": "ERR-001",
      "error_type": "DatabaseConnectionError",
      "message": "Failed to connect to database",
      "stack_trace": "Error at line 42...",
      "severity": "high",
      "service": "order-service",
      "timestamp": "2026-02-10T15:20:00Z"
    }
  }'
```

## Evento de Cancelamento de Pedido

```bash
curl -X POST http://localhost:8080/api/v1/events \
  -H "Content-Type: application/json" \
  -d '{
    "event_type": "order.cancelled",
    "data": {
      "order_id": "ORD-002",
      "customer_id": "CUST-12345",
      "reason": "customer_request",
      "cancelled_by": "customer",
      "refund_amount": 299.90,
      "cancelled_at": "2026-02-10T16:00:00Z"
    }
  }'
```

## Teste de Erro - Sem event_type (deve retornar 400)

```bash
curl -X POST http://localhost:8080/api/v1/events \
  -H "Content-Type: application/json" \
  -d '{
    "data": {
      "some": "data"
    }
  }'
```

## Teste de Erro - JSON Inválido (deve retornar 400)

```bash
curl -X POST http://localhost:8080/api/v1/events \
  -H "Content-Type: application/json" \
  -d 'invalid json'
```

## Teste de Erro - Método Não Permitido (deve retornar 405)

```bash
curl -X GET http://localhost:8080/api/v1/events
```

## Múltiplos Eventos Sequenciais

```bash
# Loop para enviar 10 eventos
for i in {1..10}; do
  curl -X POST http://localhost:8080/api/v1/events \
    -H "Content-Type: application/json" \
    -H "X-Correlation-ID: batch-test-$i" \
    -d "{
      \"event_type\": \"batch.test\",
      \"data\": {
        \"batch_id\": \"$i\",
        \"timestamp\": \"$(date -Iseconds)\"
      }
    }"
  echo ""
done
```

## Teste com jq (formata JSON)

```bash
curl -s -X POST http://localhost:8080/api/v1/events \
  -H "Content-Type: application/json" \
  -d '{
    "event_type": "test.event",
    "data": {"message": "formatted output"}
  }' | jq .
```

## Teste de Performance (Apache Bench)

```bash
# Instale apache2-utils primeiro: sudo apt-get install apache2-utils
ab -n 1000 -c 10 -p event.json -T application/json http://localhost:8080/api/v1/events
```

Onde `event.json` contém:
```json
{
  "event_type": "performance.test",
  "data": {
    "test": "load"
  }
}
```

## Teste com httpie (alternativa ao curl)

```bash
# Instale httpie primeiro: pip install httpie
http POST localhost:8080/api/v1/events \
  event_type=user.created \
  data:='{"user_id":"123","email":"test@example.com"}'
```

## Monitorar Logs em Tempo Real

```bash
# Se estiver rodando localmente
go run cmd/api/main.go 2>&1 | jq .

# Se estiver rodando com Docker
docker-compose logs -f app | jq .
```
