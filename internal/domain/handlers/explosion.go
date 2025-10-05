package handlers

import (
	"encoding/json"
	"fmt"
	"log/slog"

	"github.com/samuelmoy88/lunar-backend-engineer-challenge/internal/domain"
)

type RocketExplodeHandler struct{}

func (h *RocketExplodeHandler) EventType() string {
	return "RocketExploded"
}

func (h *RocketExplodeHandler) Handle(rocket *domain.Rocket, payload json.RawMessage, msgNum int) error {
	var explosion domain.ExplosionPayload
	if err := json.Unmarshal(payload, &explosion); err != nil {
		slog.Error("failed to unmarshal rocket exploded payload", "error", err, "payload", payload)
		return fmt.Errorf("failed to unmarshal rocket exploded payload: %w", err)
	}

	rocket.Explode(explosion.Reason)

	return nil
}
