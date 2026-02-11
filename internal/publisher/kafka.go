package publisher

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/lucasfdcampos/go-messaging-bridge/internal/ctxhelper"
	"github.com/lucasfdcampos/go-messaging-bridge/pkg/logger"
)

// AdminClient interface para mock do Kafka AdminClient
type AdminClient interface {
	CreateTopics(topics []string) error
	TopicExists(topic string) (bool, error)
	Close()
}

// MockKafkaAdminClient simula o AdminClient do Kafka
type MockKafkaAdminClient struct {
	topics map[string]bool
}

// NewMockKafkaAdminClient cria um novo mock de AdminClient
func NewMockKafkaAdminClient() *MockKafkaAdminClient {
	return &MockKafkaAdminClient{
		topics: make(map[string]bool),
	}
}

// CreateTopics simula a criação de tópicos
func (m *MockKafkaAdminClient) CreateTopics(topics []string) error {
	for _, topic := range topics {
		m.topics[topic] = true
	}
	return nil
}

// TopicExists verifica se um tópico existe
func (m *MockKafkaAdminClient) TopicExists(topic string) (bool, error) {
	exists := m.topics[topic]
	return exists, nil
}

// Close fecha o AdminClient
func (m *MockKafkaAdminClient) Close() {
	// Cleanup se necessário
}

// KafkaPublisher implementa Publisher para Kafka
type KafkaPublisher struct {
	bootstrapServers string
	adminClient      AdminClient
	defaultTopic     string
}

// KafkaConfig contém as configurações do Kafka
type KafkaConfig struct {
	BootstrapServers string
	DefaultTopic     string
}

// NewKafkaPublisher cria um novo KafkaPublisher
func NewKafkaPublisher(ctx context.Context, config KafkaConfig) (*KafkaPublisher, error) {
	logger.Info(ctx, "Inicializando KafkaPublisher",
		"bootstrap_servers", config.BootstrapServers,
		"default_topic", config.DefaultTopic,
	)

	adminClient := NewMockKafkaAdminClient()

	// Verifica se o tópico existe, se não, cria
	exists, err := adminClient.TopicExists(config.DefaultTopic)
	if err != nil {
		return nil, fmt.Errorf("erro ao verificar tópico: %w", err)
	}

	if !exists {
		logger.Info(ctx, "Tópico não existe, criando...", "topic", config.DefaultTopic)
		if err := adminClient.CreateTopics([]string{config.DefaultTopic}); err != nil {
			return nil, fmt.Errorf("erro ao criar tópico: %w", err)
		}
		logger.Info(ctx, "Tópico criado com sucesso", "topic", config.DefaultTopic)
	} else {
		logger.Info(ctx, "Tópico já existe", "topic", config.DefaultTopic)
	}

	return &KafkaPublisher{
		bootstrapServers: config.BootstrapServers,
		adminClient:      adminClient,
		defaultTopic:     config.DefaultTopic,
	}, nil
}

// Publish publica uma mensagem no Kafka
func (k *KafkaPublisher) Publish(ctx context.Context, topic string, data interface{}) error {
	correlationID := ctxhelper.GetCorrelationID(ctx)

	logger.Info(ctx, "Publicando mensagem no Kafka",
		"topic", topic,
		"bootstrap_servers", k.bootstrapServers,
	)

	// Serializa os dados para JSON
	jsonData, err := json.Marshal(data)
	if err != nil {
		logger.Error(ctx, "Erro ao serializar dados para JSON", "error", err)
		return fmt.Errorf("erro ao serializar dados: %w", err)
	}

	// Simula a publicação no Kafka
	logger.Info(ctx, "Mensagem publicada com sucesso no Kafka",
		"topic", topic,
		"message_size", len(jsonData),
		"correlation_id", correlationID,
	)

	// Simula um pequeno delay de rede
	time.Sleep(50 * time.Millisecond)

	return nil
}

// Close fecha as conexões do Kafka
func (k *KafkaPublisher) Close() error {
	logger.Info(context.Background(), "Fechando KafkaPublisher")
	k.adminClient.Close()
	return nil
}
