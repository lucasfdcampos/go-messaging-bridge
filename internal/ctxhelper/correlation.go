package ctxhelper

import (
	"context"

	"github.com/google/uuid"
)

type contextKey string

const (
	// CorrelationIDKey é a chave usada para armazenar o correlation ID no contexto
	CorrelationIDKey contextKey = "correlation_id"
)

// WithCorrelationID injeta um correlation ID no contexto.
// Se nenhum ID for fornecido, gera um novo UUID.
func WithCorrelationID(ctx context.Context, correlationID string) context.Context {
	if correlationID == "" {
		correlationID = uuid.New().String()
	}
	return context.WithValue(ctx, CorrelationIDKey, correlationID)
}

// GetCorrelationID extrai o correlation ID do contexto.
// Retorna uma string vazia se não existir.
func GetCorrelationID(ctx context.Context) string {
	if ctx == nil {
		return ""
	}

	correlationID, ok := ctx.Value(CorrelationIDKey).(string)
	if !ok {
		return ""
	}

	return correlationID
}

// EnsureCorrelationID garante que existe um correlation ID no contexto.
// Se não existir, cria um novo.
func EnsureCorrelationID(ctx context.Context) context.Context {
	if GetCorrelationID(ctx) == "" {
		return WithCorrelationID(ctx, "")
	}
	return ctx
}
