package publisher

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/lucasfdcampos/go-messaging-bridge/internal/ctxhelper"
	"github.com/lucasfdcampos/go-messaging-bridge/pkg/logger"
)

// SQSClient interface para mock do cliente SQS
type SQSClient interface {
	SendMessage(ctx context.Context, queueURL string, messageBody string, attributes map[string]string) error
}

// MockSQSClient simula o cliente SQS da AWS
type MockSQSClient struct {
	queueURL string
}

// NewMockSQSClient cria um novo mock do cliente SQS
func NewMockSQSClient(queueURL string) *MockSQSClient {
	return &MockSQSClient{
		queueURL: queueURL,
	}
}

// SendMessage simula o envio de mensagem para SQS
func (m *MockSQSClient) SendMessage(ctx context.Context, queueURL string, messageBody string, attributes map[string]string) error {
	// Simula um pequeno delay de rede
	time.Sleep(50 * time.Millisecond)
	return nil
}

// SQSPublisher implementa Publisher para AWS SQS
type SQSPublisher struct {
	queueURL string
	region   string
	client   SQSClient
}

// SQSConfig contém as configurações do SQS
type SQSConfig struct {
	QueueURL string
	Region   string
}

// NewSQSPublisher cria um novo SQSPublisher
func NewSQSPublisher(ctx context.Context, config SQSConfig) (*SQSPublisher, error) {
	logger.Info(ctx, "Inicializando SQSPublisher",
		"queue_url", config.QueueURL,
		"region", config.Region,
	)

	client := NewMockSQSClient(config.QueueURL)

	return &SQSPublisher{
		queueURL: config.QueueURL,
		region:   config.Region,
		client:   client,
	}, nil
}

// Publish publica uma mensagem no SQS
func (s *SQSPublisher) Publish(ctx context.Context, topic string, data interface{}) error {
	correlationID := ctxhelper.GetCorrelationID(ctx)

	logger.Info(ctx, "Publicando mensagem no SQS",
		"queue_url", s.queueURL,
		"topic", topic,
	)

	// Serializa os dados para JSON
	jsonData, err := json.Marshal(data)
	if err != nil {
		logger.Error(ctx, "Erro ao serializar dados para JSON", "error", err)
		return fmt.Errorf("erro ao serializar dados: %w", err)
	}

	// Prepara atributos da mensagem
	attributes := map[string]string{
		"correlation_id": correlationID,
		"topic":          topic,
	}

	// Envia mensagem
	if err := s.client.SendMessage(ctx, s.queueURL, string(jsonData), attributes); err != nil {
		logger.Error(ctx, "Erro ao enviar mensagem para SQS", "error", err)
		return fmt.Errorf("erro ao enviar mensagem: %w", err)
	}

	logger.Info(ctx, "Mensagem publicada com sucesso no SQS",
		"queue_url", s.queueURL,
		"message_size", len(jsonData),
		"correlation_id", correlationID,
	)

	return nil
}

// Close fecha as conexões do SQS
func (s *SQSPublisher) Close() error {
	logger.Info(context.Background(), "Fechando SQSPublisher")
	return nil
}
