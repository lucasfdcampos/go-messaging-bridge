package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/lucasfdcampos/go-messaging-bridge/internal/cache"
	"github.com/lucasfdcampos/go-messaging-bridge/internal/handler"
	"github.com/lucasfdcampos/go-messaging-bridge/internal/publisher"
	"github.com/lucasfdcampos/go-messaging-bridge/internal/service"
	"github.com/lucasfdcampos/go-messaging-bridge/pkg/logger"
)

func main() {
	// Inicializa o logger
	logLevel := getEnv("LOG_LEVEL", "info")
	logger.Init(logLevel)

	ctx := context.Background()
	logger.WithContext(ctx).Info("Iniciando aplicação go-messaging-bridge")

	// Inicializa dependências
	deps, err := initDependencies(ctx)
	if err != nil {
		logger.WithContext(ctx).Error("Erro ao inicializar dependências", "error", err)
		os.Exit(1)
	}

	// Registra handlers HTTP
	mux := http.NewServeMux()
	registerHandlers(mux, deps.eventHandler)

	// Configurações do servidor HTTP
	port := getEnv("PORT", "8080")
	addr := fmt.Sprintf(":%s", port)

	server := &http.Server{
		Addr:         addr,
		Handler:      mux,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Canal para capturar sinais de shutdown
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)

	// Inicia o servidor em uma goroutine
	go func() {
		logger.WithContext(ctx).Info("Servidor HTTP iniciado", "port", port)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.WithContext(ctx).Error("Erro ao iniciar servidor HTTP", "error", err)
			os.Exit(1)
		}
	}()

	// Aguarda sinal de shutdown
	<-stop
	logger.WithContext(ctx).Info("Recebido sinal de shutdown, encerrando gracefully...")

	// Shutdown graceful com timeout
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		logger.WithContext(ctx).Error("Erro durante shutdown do servidor", "error", err)
	}

	// Fecha dependências
	if err := deps.close(); err != nil {
		logger.WithContext(ctx).Error("Erro ao fechar dependências", "error", err)
	}

	logger.WithContext(ctx).Info("Aplicação encerrada")
}

// dependencies contém todas as dependências da aplicação
type dependencies struct {
	cacheRepo      *cache.CacheRepository
	kafkaPublisher publisher.Publisher
	sqsPublisher   publisher.Publisher
	trackerService *service.TrackerService
	eventHandler   *handler.EventHandler
}

// close fecha todas as dependências
func (d *dependencies) close() error {
	return d.trackerService.Close()
}

// initDependencies inicializa todas as dependências da aplicação
func initDependencies(ctx context.Context) (*dependencies, error) {
	logger.WithContext(ctx).Info("Inicializando dependências")

	// Inicializa cache repository
	cacheConfig := cache.Config{
		Endpoint: getEnv("CACHE_ENDPOINT", "localhost:6379"),
		TTL:      time.Hour,
	}

	cacheRepo, err := cache.NewCacheRepository(ctx, cacheConfig)
	if err != nil {
		return nil, fmt.Errorf("erro ao criar cache repository: %w", err)
	}

	// Inicializa Kafka publisher
	kafkaConfig := publisher.KafkaConfig{
		BootstrapServers: getEnv("KAFKA_BOOTSTRAP_SERVERS", "localhost:9092"),
		DefaultTopic:     getEnv("KAFKA_TOPIC", "events"),
	}

	kafkaPublisher, err := publisher.NewKafkaPublisher(ctx, kafkaConfig)
	if err != nil {
		return nil, fmt.Errorf("erro ao criar kafka publisher: %w", err)
	}

	// Inicializa SQS publisher
	sqsConfig := publisher.SQSConfig{
		QueueURL: getEnv("SQS_QUEUE_URL", "https://sqs.us-east-1.amazonaws.com/123456789/events"),
		Region:   getEnv("AWS_REGION", "us-east-1"),
	}

	sqsPublisher, err := publisher.NewSQSPublisher(ctx, sqsConfig)
	if err != nil {
		return nil, fmt.Errorf("erro ao criar sqs publisher: %w", err)
	}

	// Inicializa tracker service
	trackerConfig := service.Config{
		CacheRepo:      cacheRepo,
		KafkaPublisher: kafkaPublisher,
		SQSPublisher:   sqsPublisher,
		MaxConcurrency: 10,
		PublishTimeout: 30 * time.Second,
	}

	trackerService, err := service.NewTrackerService(ctx, trackerConfig)
	if err != nil {
		return nil, fmt.Errorf("erro ao criar tracker service: %w", err)
	}

	// Inicializa event handler
	eventHandler := handler.NewEventHandler(trackerService)

	logger.WithContext(ctx).Info("Dependências inicializadas com sucesso")

	return &dependencies{
		cacheRepo:      cacheRepo,
		kafkaPublisher: kafkaPublisher,
		sqsPublisher:   sqsPublisher,
		trackerService: trackerService,
		eventHandler:   eventHandler,
	}, nil
}

// registerHandlers registra todos os handlers HTTP
func registerHandlers(mux *http.ServeMux, eventHandler *handler.EventHandler) {
	mux.HandleFunc("/health", eventHandler.HealthCheck)
	mux.HandleFunc("/api/v1/events", eventHandler.TrackEvent)
	mux.HandleFunc("/api/v1/events/batch", eventHandler.TrackEvents)
	mux.HandleFunc("/api/v1/events/get", eventHandler.GetEvent)
}

// getEnv retorna o valor de uma variável de ambiente ou um valor padrão
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
