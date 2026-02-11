package service

import (
	"context"
	"fmt"
	"time"

	"golang.org/x/sync/errgroup"

	"github.com/lucasfdcampos/go-messaging-bridge/internal/cache"
	"github.com/lucasfdcampos/go-messaging-bridge/internal/publisher"
	"github.com/lucasfdcampos/go-messaging-bridge/pkg/logger"
)

// TrackerService gerencia o rastreamento e publicação de eventos
type TrackerService struct {
	cacheRepo      *cache.CacheRepository
	kafkaPublisher publisher.Publisher
	sqsPublisher   publisher.Publisher
	maxConcurrency int
	publishTimeout time.Duration
}

// Config contém as configurações do TrackerService
type Config struct {
	CacheRepo      *cache.CacheRepository
	KafkaPublisher publisher.Publisher
	SQSPublisher   publisher.Publisher
	MaxConcurrency int
	PublishTimeout time.Duration
}

// Event representa um evento a ser rastreado e publicado
type Event struct {
	ID        string                 `json:"id"`
	Type      string                 `json:"type"`
	Timestamp time.Time              `json:"timestamp"`
	Data      map[string]interface{} `json:"data"`
}

// NewTrackerService cria um novo TrackerService
func NewTrackerService(ctx context.Context, config Config) (*TrackerService, error) {
	logger.WithContext(ctx).Info("Inicializando TrackerService",
		"max_concurrency", config.MaxConcurrency,
		"publish_timeout", config.PublishTimeout,
	)

	if config.CacheRepo == nil {
		return nil, fmt.Errorf("cache repository é obrigatório")
	}
	if config.KafkaPublisher == nil {
		return nil, fmt.Errorf("kafka publisher é obrigatório")
	}
	if config.SQSPublisher == nil {
		return nil, fmt.Errorf("sqs publisher é obrigatório")
	}

	if config.MaxConcurrency <= 0 {
		config.MaxConcurrency = 10
	}
	if config.PublishTimeout <= 0 {
		config.PublishTimeout = 30 * time.Second
	}

	return &TrackerService{
		cacheRepo:      config.CacheRepo,
		kafkaPublisher: config.KafkaPublisher,
		sqsPublisher:   config.SQSPublisher,
		maxConcurrency: config.MaxConcurrency,
		publishTimeout: config.PublishTimeout,
	}, nil
}

// TrackEvent rastreia um evento no cache e o publica em ambos os publishers
func (s *TrackerService) TrackEvent(ctx context.Context, event Event) error {
	logger.WithContext(ctx).Info("Rastreando evento",
		"event_id", event.ID,
		"event_type", event.Type,
	)

	// Verifica se o evento já foi processado
	cacheKey := fmt.Sprintf("event:%s", event.ID)
	exists, err := s.cacheRepo.Exists(ctx, cacheKey)
	if err != nil {
		logger.WithContext(ctx).Error("Erro ao verificar cache", "error", err, "event_id", event.ID)
		return fmt.Errorf("erro ao verificar cache: %w", err)
	}

	if exists {
		logger.WithContext(ctx).Warn("Evento já processado", "event_id", event.ID)
		return fmt.Errorf("evento já processado: %s", event.ID)
	}

	// Executa cache SET, Kafka e SQS em PARALELO usando errgroup
	if err := s.processEventParallel(ctx, cacheKey, event); err != nil {
		logger.WithContext(ctx).Error("Erro ao processar evento", "error", err, "event_id", event.ID)
		return fmt.Errorf("erro ao processar evento: %w", err)
	}

	logger.WithContext(ctx).Info("Evento rastreado e publicado com sucesso", "event_id", event.ID)
	return nil
}

// processEventParallel executa cache SET, Kafka e SQS em PARALELO
func (s *TrackerService) processEventParallel(ctx context.Context, cacheKey string, event Event) error {
	// Cria um contexto com timeout
	ctx, cancel := context.WithTimeout(ctx, s.publishTimeout)
	defer cancel()

	// Cria um errgroup para executar as 3 operações em paralelo
	g, gCtx := errgroup.WithContext(ctx)

	// Goroutine 1: SET no ElastiCache
	g.Go(func() error {
		logger.WithContext(gCtx).Debug("Salvando no cache", "event_id", event.ID)
		if err := s.cacheRepo.Set(gCtx, cacheKey, event); err != nil {
			return fmt.Errorf("cache: %w", err)
		}
		logger.WithContext(gCtx).Debug("Salvo no cache com sucesso", "event_id", event.ID)
		return nil
	})

	// Goroutine 2: Publica no Kafka
	g.Go(func() error {
		logger.WithContext(gCtx).Debug("Publicando no Kafka", "event_id", event.ID)
		if err := s.kafkaPublisher.Publish(gCtx, event.Type, event); err != nil {
			return fmt.Errorf("kafka: %w", err)
		}
		logger.WithContext(gCtx).Debug("Publicado no Kafka com sucesso", "event_id", event.ID)
		return nil
	})

	// Goroutine 3: Publica no SQS
	g.Go(func() error {
		logger.WithContext(gCtx).Debug("Publicando no SQS", "event_id", event.ID)
		if err := s.sqsPublisher.Publish(gCtx, event.Type, event); err != nil {
			return fmt.Errorf("sqs: %w", err)
		}
		logger.WithContext(gCtx).Debug("Publicado no SQS com sucesso", "event_id", event.ID)
		return nil
	})

	// Aguarda todas as 3 operações terminarem
	if err := g.Wait(); err != nil {
		return fmt.Errorf("erro em uma ou mais operações paralelas: %w", err)
	}

	return nil
}

// publishToAll publica o evento em todos os publishers usando errgroup
func (s *TrackerService) publishToAll(ctx context.Context, event Event) error {
	// Cria um contexto com timeout
	ctx, cancel := context.WithTimeout(ctx, s.publishTimeout)
	defer cancel()

	// Cria um errgroup para executar as publicações em paralelo
	g, gCtx := errgroup.WithContext(ctx)

	// Publica no Kafka
	g.Go(func() error {
		logger.WithContext(gCtx).Debug("Publicando no Kafka", "event_id", event.ID)
		if err := s.kafkaPublisher.Publish(gCtx, event.Type, event); err != nil {
			return fmt.Errorf("kafka: %w", err)
		}
		logger.WithContext(gCtx).Debug("Publicado no Kafka com sucesso", "event_id", event.ID)
		return nil
	})

	// Publica no SQS
	g.Go(func() error {
		logger.WithContext(gCtx).Debug("Publicando no SQS", "event_id", event.ID)
		if err := s.sqsPublisher.Publish(gCtx, event.Type, event); err != nil {
			return fmt.Errorf("sqs: %w", err)
		}
		logger.WithContext(gCtx).Debug("Publicado no SQS com sucesso", "event_id", event.ID)
		return nil
	})

	// Aguarda todas as publicações
	if err := g.Wait(); err != nil {
		return fmt.Errorf("erro ao publicar em um ou mais publishers: %w", err)
	}

	return nil
}

// TrackEvents rastreia múltiplos eventos em paralelo usando errgroup
func (s *TrackerService) TrackEvents(ctx context.Context, events []Event) error {
	logger.WithContext(ctx).Info("Rastreando múltiplos eventos", "count", len(events))

	if len(events) == 0 {
		return nil
	}

	// Cria um errgroup com limite de concorrência
	g, gCtx := errgroup.WithContext(ctx)
	g.SetLimit(s.maxConcurrency)

	// Processa cada evento
	for _, event := range events {
		event := event // Captura a variável do loop
		g.Go(func() error {
			return s.TrackEvent(gCtx, event)
		})
	}

	// Aguarda todos os eventos serem processados
	if err := g.Wait(); err != nil {
		logger.WithContext(ctx).Error("Erro ao rastrear eventos", "error", err)
		return fmt.Errorf("erro ao rastrear eventos: %w", err)
	}

	logger.WithContext(ctx).Info("Todos os eventos rastreados com sucesso", "count", len(events))
	return nil
}

// GetEvent recupera um evento do cache
func (s *TrackerService) GetEvent(ctx context.Context, eventID string) (*Event, error) {
	logger.WithContext(ctx).Debug("Recuperando evento do cache", "event_id", eventID)

	cacheKey := fmt.Sprintf("event:%s", eventID)
	var event Event

	if err := s.cacheRepo.Get(ctx, cacheKey, &event); err != nil {
		logger.WithContext(ctx).Debug("Evento não encontrado no cache", "event_id", eventID)
		return nil, fmt.Errorf("evento não encontrado: %w", err)
	}

	logger.WithContext(ctx).Debug("Evento recuperado do cache", "event_id", eventID)
	return &event, nil
}

// Close fecha as conexões dos publishers
func (s *TrackerService) Close() error {
	logger.WithContext(context.Background()).Info("Fechando TrackerService")

	g := &errgroup.Group{}

	g.Go(func() error {
		if err := s.kafkaPublisher.Close(); err != nil {
			return fmt.Errorf("kafka: %w", err)
		}
		return nil
	})

	g.Go(func() error {
		if err := s.sqsPublisher.Close(); err != nil {
			return fmt.Errorf("sqs: %w", err)
		}
		return nil
	})

	if err := g.Wait(); err != nil {
		return fmt.Errorf("erro ao fechar publishers: %w", err)
	}

	return nil
}
