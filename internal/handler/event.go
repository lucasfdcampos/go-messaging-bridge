package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/google/uuid"

	"github.com/lucasfdcampos/go-messaging-bridge/internal/ctxhelper"
	"github.com/lucasfdcampos/go-messaging-bridge/internal/service"
	"github.com/lucasfdcampos/go-messaging-bridge/pkg/logger"
)

// EventHandler gerencia as requisições HTTP relacionadas a eventos
type EventHandler struct {
	trackerService *service.TrackerService
}

// NewEventHandler cria um novo EventHandler
func NewEventHandler(trackerService *service.TrackerService) *EventHandler {
	return &EventHandler{
		trackerService: trackerService,
	}
}

// TrackEventRequest representa o corpo da requisição para rastrear um evento
type TrackEventRequest struct {
	Type string                 `json:"event_type"`
	Data map[string]interface{} `json:"data"`
}

// TrackEventResponse representa a resposta ao rastrear um evento
type TrackEventResponse struct {
	EventID   string    `json:"event_id"`
	Type      string    `json:"type"`
	Timestamp time.Time `json:"timestamp"`
	Message   string    `json:"message"`
}

// ErrorResponse representa uma resposta de erro
type ErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message"`
}

// TrackEvent processa uma requisição para rastrear um evento
func (h *EventHandler) TrackEvent(w http.ResponseWriter, r *http.Request) {
	// Garante que existe um correlation ID
	ctx := ctxhelper.EnsureCorrelationID(r.Context())

	logger.WithContext(ctx).Info("Recebendo requisição para rastrear evento")

	// Valida método HTTP
	if r.Method != http.MethodPost {
		h.respondError(w, ctx, http.StatusMethodNotAllowed, "método não permitido", "")
		return
	}

	// Decodifica o corpo da requisição
	var req TrackEventRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.respondError(w, ctx, http.StatusBadRequest, "corpo da requisição inválido", err.Error())
		return
	}

	// Valida campos obrigatórios
	if req.Type == "" {
		h.respondError(w, ctx, http.StatusBadRequest, "campo 'type' é obrigatório", "")
		return
	}

	// Cria o evento
	event := service.Event{
		ID:        uuid.New().String(),
		Type:      req.Type,
		Timestamp: time.Now(),
		Data:      req.Data,
	}

	// Rastreia o evento
	if err := h.trackerService.TrackEvent(ctx, event); err != nil {
		logger.WithContext(ctx).Error("Erro ao rastrear evento", "error", err)
		h.respondError(w, ctx, http.StatusInternalServerError, "erro ao rastrear evento", err.Error())
		return
	}

	// Responde com sucesso
	response := TrackEventResponse{
		EventID:   event.ID,
		Type:      event.Type,
		Timestamp: event.Timestamp,
		Message:   "evento rastreado com sucesso",
	}

	h.respondJSON(w, ctx, http.StatusCreated, response)
}

// GetEvent processa uma requisição para recuperar um evento
func (h *EventHandler) GetEvent(w http.ResponseWriter, r *http.Request) {
	// Garante que existe um correlation ID
	ctx := ctxhelper.EnsureCorrelationID(r.Context())

	logger.WithContext(ctx).Info("Recebendo requisição para recuperar evento")

	// Valida método HTTP
	if r.Method != http.MethodGet {
		h.respondError(w, ctx, http.StatusMethodNotAllowed, "método não permitido", "")
		return
	}

	// Extrai o event_id da query string
	eventID := r.URL.Query().Get("event_id")
	if eventID == "" {
		h.respondError(w, ctx, http.StatusBadRequest, "parâmetro 'event_id' é obrigatório", "")
		return
	}

	// Recupera o evento
	event, err := h.trackerService.GetEvent(ctx, eventID)
	if err != nil {
		logger.WithContext(ctx).Error("Erro ao recuperar evento", "error", err, "event_id", eventID)
		h.respondError(w, ctx, http.StatusNotFound, "evento não encontrado", err.Error())
		return
	}

	// Responde com sucesso
	h.respondJSON(w, ctx, http.StatusOK, event)
}

// TrackEventsRequest representa o corpo da requisição para rastrear múltiplos eventos
type TrackEventsRequest struct {
	Events []TrackEventRequest `json:"events"`
}

// TrackEventsResponse representa a resposta ao rastrear múltiplos eventos
type TrackEventsResponse struct {
	Count   int    `json:"count"`
	Message string `json:"message"`
}

// TrackEvents processa uma requisição para rastrear múltiplos eventos
func (h *EventHandler) TrackEvents(w http.ResponseWriter, r *http.Request) {
	// Garante que existe um correlation ID
	ctx := ctxhelper.EnsureCorrelationID(r.Context())

	logger.WithContext(ctx).Info("Recebendo requisição para rastrear múltiplos eventos")

	// Valida método HTTP
	if r.Method != http.MethodPost {
		h.respondError(w, ctx, http.StatusMethodNotAllowed, "método não permitido", "")
		return
	}

	// Decodifica o corpo da requisição
	var req TrackEventsRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.respondError(w, ctx, http.StatusBadRequest, "corpo da requisição inválido", err.Error())
		return
	}

	// Valida se há eventos
	if len(req.Events) == 0 {
		h.respondError(w, ctx, http.StatusBadRequest, "lista de eventos não pode estar vazia", "")
		return
	}

	// Converte as requisições em eventos
	events := make([]service.Event, len(req.Events))
	for i, eventReq := range req.Events {
		if eventReq.Type == "" {
			h.respondError(w, ctx, http.StatusBadRequest, "campo 'type' é obrigatório em todos os eventos", "")
			return
		}

		events[i] = service.Event{
			ID:        uuid.New().String(),
			Type:      eventReq.Type,
			Timestamp: time.Now(),
			Data:      eventReq.Data,
		}
	}

	// Rastreia os eventos
	if err := h.trackerService.TrackEvents(ctx, events); err != nil {
		logger.WithContext(ctx).Error("Erro ao rastrear eventos", "error", err)
		h.respondError(w, ctx, http.StatusInternalServerError, "erro ao rastrear eventos", err.Error())
		return
	}

	// Responde com sucesso
	response := TrackEventsResponse{
		Count:   len(events),
		Message: "eventos rastreados com sucesso",
	}

	h.respondJSON(w, ctx, http.StatusCreated, response)
}

// HealthCheck processa uma requisição de health check
func (h *EventHandler) HealthCheck(w http.ResponseWriter, r *http.Request) {
	ctx := ctxhelper.EnsureCorrelationID(r.Context())

	response := map[string]interface{}{
		"status":    "ok",
		"timestamp": time.Now(),
	}

	h.respondJSON(w, ctx, http.StatusOK, response)
}

// respondJSON envia uma resposta JSON
func (h *EventHandler) respondJSON(w http.ResponseWriter, ctx context.Context, statusCode int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	if err := json.NewEncoder(w).Encode(data); err != nil {
		logger.WithContext(ctx).Error("Erro ao codificar resposta JSON", "error", err)
	}
}

// respondError envia uma resposta de erro JSON
func (h *EventHandler) respondError(w http.ResponseWriter, ctx context.Context, statusCode int, message string, details string) {
	response := ErrorResponse{
		Error:   http.StatusText(statusCode),
		Message: message,
	}

	if details != "" {
		logger.WithContext(ctx).Debug("Detalhes do erro", "details", details)
	}

	h.respondJSON(w, ctx, statusCode, response)
}
