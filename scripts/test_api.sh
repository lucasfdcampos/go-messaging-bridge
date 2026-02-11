#!/bin/bash

# Script de teste para Go Messaging Bridge
# Este script demonstra como testar diferentes cenários da API

BASE_URL="http://localhost:8080"

# Cores para output
GREEN='\033[0;32m'
RED='\033[0;31m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

echo -e "${YELLOW}================================${NC}"
echo -e "${YELLOW}Go Messaging Bridge - Test Suite${NC}"
echo -e "${YELLOW}================================${NC}\n"

# Função para verificar se a aplicação está rodando
check_health() {
    echo -e "${YELLOW}1. Verificando saúde da aplicação...${NC}"
    response=$(curl -s -w "\n%{http_code}" $BASE_URL/health)
    http_code=$(echo "$response" | tail -n1)
    body=$(echo "$response" | sed '$d')
    
    if [ "$http_code" -eq 200 ]; then
        echo -e "${GREEN}✓ Aplicação está saudável${NC}"
        echo "Response: $body"
    else
        echo -e "${RED}✗ Aplicação não está respondendo (HTTP $http_code)${NC}"
        exit 1
    fi
    echo ""
}

# Função para testar criação de usuário
test_user_created_event() {
    echo -e "${YELLOW}2. Testando evento: user.created${NC}"
    
    correlation_id="test-user-$(date +%s)"
    
    response=$(curl -s -w "\n%{http_code}" -X POST $BASE_URL/api/v1/events \
        -H "Content-Type: application/json" \
        -H "X-Correlation-ID: $correlation_id" \
        -d '{
            "event_type": "user.created",
            "data": {
                "user_id": "12345",
                "email": "john.doe@example.com",
                "name": "John Doe",
                "created_at": "2026-02-10T15:04:05Z"
            }
        }')
    
    http_code=$(echo "$response" | tail -n1)
    body=$(echo "$response" | sed '$d')
    
    if [ "$http_code" -eq 200 ]; then
        echo -e "${GREEN}✓ Evento user.created enviado com sucesso${NC}"
        echo "Correlation ID: $correlation_id"
        echo "Response: $body"
    else
        echo -e "${RED}✗ Falha ao enviar evento (HTTP $http_code)${NC}"
        echo "Response: $body"
    fi
    echo ""
}

# Função para testar criação de pedido
test_order_created_event() {
    echo -e "${YELLOW}3. Testando evento: order.created${NC}"
    
    correlation_id="test-order-$(date +%s)"
    
    response=$(curl -s -w "\n%{http_code}" -X POST $BASE_URL/api/v1/events \
        -H "Content-Type: application/json" \
        -H "X-Correlation-ID: $correlation_id" \
        -d '{
            "event_type": "order.created",
            "data": {
                "order_id": "ORD-001",
                "customer_id": "CUST-12345",
                "amount": 99.90,
                "currency": "BRL",
                "items": [
                    {
                        "product_id": "PROD-001",
                        "quantity": 2,
                        "price": 49.95
                    }
                ]
            }
        }')
    
    http_code=$(echo "$response" | tail -n1)
    body=$(echo "$response" | sed '$d')
    
    if [ "$http_code" -eq 200 ]; then
        echo -e "${GREEN}✓ Evento order.created enviado com sucesso${NC}"
        echo "Correlation ID: $correlation_id"
        echo "Response: $body"
    else
        echo -e "${RED}✗ Falha ao enviar evento (HTTP $http_code)${NC}"
        echo "Response: $body"
    fi
    echo ""
}

# Função para testar pagamento processado
test_payment_processed_event() {
    echo -e "${YELLOW}4. Testando evento: payment.processed${NC}"
    
    correlation_id="test-payment-$(date +%s)"
    
    response=$(curl -s -w "\n%{http_code}" -X POST $BASE_URL/api/v1/events \
        -H "Content-Type: application/json" \
        -H "X-Correlation-ID: $correlation_id" \
        -d '{
            "event_type": "payment.processed",
            "data": {
                "payment_id": "PAY-001",
                "order_id": "ORD-001",
                "status": "approved",
                "amount": 99.90,
                "payment_method": "credit_card",
                "processed_at": "2026-02-10T15:10:30Z"
            }
        }')
    
    http_code=$(echo "$response" | tail -n1)
    body=$(echo "$response" | sed '$d')
    
    if [ "$http_code" -eq 200 ]; then
        echo -e "${GREEN}✓ Evento payment.processed enviado com sucesso${NC}"
        echo "Correlation ID: $correlation_id"
        echo "Response: $body"
    else
        echo -e "${RED}✗ Falha ao enviar evento (HTTP $http_code)${NC}"
        echo "Response: $body"
    fi
    echo ""
}

# Função para testar evento sem event_type (deve falhar)
test_invalid_event() {
    echo -e "${YELLOW}5. Testando evento inválido (sem event_type)${NC}"
    
    response=$(curl -s -w "\n%{http_code}" -X POST $BASE_URL/api/v1/events \
        -H "Content-Type: application/json" \
        -d '{
            "data": {
                "some": "data"
            }
        }')
    
    http_code=$(echo "$response" | tail -n1)
    body=$(echo "$response" | sed '$d')
    
    if [ "$http_code" -eq 400 ]; then
        echo -e "${GREEN}✓ Validação funcionando corretamente (HTTP 400)${NC}"
        echo "Response: $body"
    else
        echo -e "${RED}✗ Validação não funcionou como esperado (HTTP $http_code)${NC}"
        echo "Response: $body"
    fi
    echo ""
}

# Função para teste de carga (múltiplos eventos)
test_load() {
    echo -e "${YELLOW}6. Teste de carga (10 eventos simultâneos)${NC}"
    
    success_count=0
    fail_count=0
    
    for i in {1..10}; do
        correlation_id="load-test-$i-$(date +%s)"
        
        response=$(curl -s -w "\n%{http_code}" -X POST $BASE_URL/api/v1/events \
            -H "Content-Type: application/json" \
            -H "X-Correlation-ID: $correlation_id" \
            -d "{
                \"event_type\": \"load.test\",
                \"data\": {
                    \"test_id\": \"$i\",
                    \"timestamp\": \"$(date -Iseconds)\"
                }
            }")
        
        http_code=$(echo "$response" | tail -n1)
        
        if [ "$http_code" -eq 200 ]; then
            ((success_count++))
        else
            ((fail_count++))
        fi
    done
    
    echo -e "${GREEN}✓ Sucessos: $success_count${NC}"
    if [ $fail_count -gt 0 ]; then
        echo -e "${RED}✗ Falhas: $fail_count${NC}"
    fi
    echo ""
}

# Executa todos os testes
check_health
test_user_created_event
test_order_created_event
test_payment_processed_event
test_invalid_event
test_load

echo -e "${YELLOW}================================${NC}"
echo -e "${GREEN}Testes finalizados!${NC}"
echo -e "${YELLOW}================================${NC}"
