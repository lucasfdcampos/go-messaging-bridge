package cache

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/lucasfdcampos/go-messaging-bridge/pkg/logger"
)

// CacheClient interface para mock do ElastiCache
type CacheClient interface {
	Get(ctx context.Context, key string) (string, error)
	Set(ctx context.Context, key string, value string, ttl time.Duration) error
	Delete(ctx context.Context, key string) error
	Exists(ctx context.Context, key string) (bool, error)
}

// MockCacheClient simula o cliente do ElastiCache
type MockCacheClient struct {
	data map[string]cacheEntry
}

type cacheEntry struct {
	value      string
	expiration time.Time
}

// NewMockCacheClient cria um novo mock do cliente de cache
func NewMockCacheClient() *MockCacheClient {
	return &MockCacheClient{
		data: make(map[string]cacheEntry),
	}
}

// Get retorna um valor do cache
func (m *MockCacheClient) Get(ctx context.Context, key string) (string, error) {
	entry, exists := m.data[key]
	if !exists {
		return "", fmt.Errorf("key not found: %s", key)
	}

	// Verifica expiração
	if !entry.expiration.IsZero() && time.Now().After(entry.expiration) {
		delete(m.data, key)
		return "", fmt.Errorf("key expired: %s", key)
	}

	return entry.value, nil
}

// Set armazena um valor no cache
func (m *MockCacheClient) Set(ctx context.Context, key string, value string, ttl time.Duration) error {
	var expiration time.Time
	if ttl > 0 {
		expiration = time.Now().Add(ttl)
	}

	m.data[key] = cacheEntry{
		value:      value,
		expiration: expiration,
	}

	return nil
}

// Delete remove um valor do cache
func (m *MockCacheClient) Delete(ctx context.Context, key string) error {
	delete(m.data, key)
	return nil
}

// Exists verifica se uma chave existe no cache
func (m *MockCacheClient) Exists(ctx context.Context, key string) (bool, error) {
	entry, exists := m.data[key]
	if !exists {
		return false, nil
	}

	// Verifica expiração
	if !entry.expiration.IsZero() && time.Now().After(entry.expiration) {
		delete(m.data, key)
		return false, nil
	}

	return true, nil
}

// CacheRepository gerencia operações de cache
type CacheRepository struct {
	client CacheClient
	ttl    time.Duration
}

// Config contém as configurações do cache
type Config struct {
	Endpoint string
	TTL      time.Duration
}

// NewCacheRepository cria um novo CacheRepository
func NewCacheRepository(ctx context.Context, config Config) (*CacheRepository, error) {
	logger.WithContext(ctx).Info("Inicializando CacheRepository",
		"endpoint", config.Endpoint,
		"ttl", config.TTL,
	)

	client := NewMockCacheClient()

	return &CacheRepository{
		client: client,
		ttl:    config.TTL,
	}, nil
}

// Get retorna um valor do cache e deserializa para o tipo especificado
func (r *CacheRepository) Get(ctx context.Context, key string, dest interface{}) error {
	logger.WithContext(ctx).Debug("Buscando valor no cache", "key", key)

	value, err := r.client.Get(ctx, key)
	if err != nil {
		logger.WithContext(ctx).Debug("Cache miss", "key", key, "error", err)
		return fmt.Errorf("cache miss: %w", err)
	}

	if err := json.Unmarshal([]byte(value), dest); err != nil {
		logger.WithContext(ctx).Error("Erro ao deserializar valor do cache", "error", err, "key", key)
		return fmt.Errorf("erro ao deserializar: %w", err)
	}

	logger.WithContext(ctx).Debug("Cache hit", "key", key)
	return nil
}

// Set serializa e armazena um valor no cache
func (r *CacheRepository) Set(ctx context.Context, key string, value interface{}) error {
	logger.WithContext(ctx).Debug("Armazenando valor no cache", "key", key)

	jsonData, err := json.Marshal(value)
	if err != nil {
		logger.WithContext(ctx).Error("Erro ao serializar valor", "error", err, "key", key)
		return fmt.Errorf("erro ao serializar: %w", err)
	}

	if err := r.client.Set(ctx, key, string(jsonData), r.ttl); err != nil {
		logger.WithContext(ctx).Error("Erro ao armazenar no cache", "error", err, "key", key)
		return fmt.Errorf("erro ao armazenar: %w", err)
	}

	logger.WithContext(ctx).Debug("Valor armazenado no cache", "key", key, "ttl", r.ttl)
	return nil
}

// Delete remove um valor do cache
func (r *CacheRepository) Delete(ctx context.Context, key string) error {
	logger.WithContext(ctx).Debug("Removendo valor do cache", "key", key)

	if err := r.client.Delete(ctx, key); err != nil {
		logger.WithContext(ctx).Error("Erro ao remover do cache", "error", err, "key", key)
		return fmt.Errorf("erro ao remover: %w", err)
	}

	logger.WithContext(ctx).Debug("Valor removido do cache", "key", key)
	return nil
}

// Exists verifica se uma chave existe no cache
func (r *CacheRepository) Exists(ctx context.Context, key string) (bool, error) {
	exists, err := r.client.Exists(ctx, key)
	if err != nil {
		logger.WithContext(ctx).Error("Erro ao verificar existência no cache", "error", err, "key", key)
		return false, fmt.Errorf("erro ao verificar: %w", err)
	}

	return exists, nil
}
