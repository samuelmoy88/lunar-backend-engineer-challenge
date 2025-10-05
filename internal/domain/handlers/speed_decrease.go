package handlers

import (
	"encoding/json"
	"fmt"
	"log/slog"

	"github.com/samuelmoy88/lunar-backend-engineer-challenge/internal/domain"
)

type SpeedDecreaseHandler struct{}

func (h *SpeedDecreaseHandler) EventType() string {
	return "RocketSpeedDecreased"
}

func (h *SpeedDecreaseHandler) Handle(rocket *domain.Rocket, payload json.RawMessage, msgNum int) error {
	var change domain.SpeedChangePayload
	if err := json.Unmarshal(payload, &change); err != nil {
		slog.Error("failed to unmarshal speed decreased payload", "error", err, "payload", payload)
		return fmt.Errorf("failed to unmarshal speed decreased payload: %w", err)
	}

	rocket.DecreaseSpeed(change.By)

	return nil
}
