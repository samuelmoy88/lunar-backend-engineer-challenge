// internal/api/messages.go
package api

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/samuelmoy88/lunar-backend-engineer-challenge/internal/domain"
	"github.com/samuelmoy88/lunar-backend-engineer-challenge/internal/storage"
)

type MessageHandler struct {
	store  *storage.Store
	logger *slog.Logger
}

func NewMessageHandler(store *storage.Store, logger *slog.Logger) *MessageHandler {
	return &MessageHandler{
		store:  store,
		logger: logger,
	}
}

type IncomingMessage struct {
	Metadata struct {
		Channel       string `json:"channel"`
		MessageNumber int    `json:"messageNumber"`
		MessageTime   string `json:"messageTime"`
		MessageType   string `json:"messageType"`
	} `json:"metadata"`
	Message json.RawMessage `json:"message"`
}

func (h *MessageHandler) HandleMessages(w http.ResponseWriter, r *http.Request) {
	var msg IncomingMessage

	if err := json.NewDecoder(r.Body).Decode(&msg); err != nil {
		h.logger.Error("failed to decode message", "error", err)
		http.Error(w, "invalid JSON", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	event := domain.Event{
		Channel:       msg.Metadata.Channel,
		MessageNumber: msg.Metadata.MessageNumber,
		MessageType:   msg.Metadata.MessageType,
		MessageTime:   msg.Metadata.MessageTime,
		Payload:       msg.Message,
	}

	if err := h.store.ProcessEvent(event); err != nil {
		h.logger.Error("failed to process event",
			"channel", event.Channel,
			"messageType", event.MessageType,
			"error", err,
		)
		http.Error(w, "failed to process event", http.StatusInternalServerError)
		return
	}
	slog.Info("event processed", "event", event, "payload", string(event.Payload))

	w.WriteHeader(http.StatusOK)
}

func (h *MessageHandler) HandleGetRocket(w http.ResponseWriter, r *http.Request) {
	// Extract ID from path: GET /rockets/{id}
	id := r.PathValue("id")

	rocket, exists := h.store.GetRocket(id)
	if !exists {
		http.Error(w, "rocket not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(rocket)
}

func (h *MessageHandler) HandleListRockets(w http.ResponseWriter, r *http.Request) {
	rockets := h.store.ListRockets()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(rockets)
}
