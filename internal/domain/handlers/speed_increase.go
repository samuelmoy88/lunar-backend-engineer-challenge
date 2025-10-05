package handlers

import (
	"encoding/json"
	"fmt"
	"log/slog"

	"github.com/samuelmoy88/lunar-backend-engineer-challenge/internal/domain"
)

type SpeedIncreaseHandler struct{}

func (h *SpeedIncreaseHandler) EventType() string {
	return "RocketSpeedIncreased"
}

func (h *SpeedIncreaseHandler) Handle(rocket *domain.Rocket, payload json.RawMessage, msgNum int) error {
	var increase domain.SpeedChangePayload
	if err := json.Unmarshal(payload, &increase); err != nil {
		slog.Error("failed to unmarshal speed increased payload", "error", err, "payload", payload)
		return fmt.Errorf("failed to unmarshal speed increased payload: %w", err)
	}

	rocket.IncreaseSpeed(increase.By)

	return nil
}
