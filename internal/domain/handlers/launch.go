package handlers

import (
	"encoding/json"
	"fmt"
	"log/slog"

	"github.com/samuelmoy88/lunar-backend-engineer-challenge/internal/domain"
)

type LaunchHandler struct{}

func (h *LaunchHandler) EventType() string {
	return "RocketLaunched"
}

func (h *LaunchHandler) Handle(rocket *domain.Rocket, payload json.RawMessage, msgNum int) error {
	var launch domain.LaunchPayload
	if err := json.Unmarshal(payload, &launch); err != nil {
		slog.Error("failed to unmarshal launched payload", "error", err, "payload", payload)
		return fmt.Errorf("failed to unmarshal launched payload: %w", err)
	}
	fmt.Println("payload es", string(payload))

	rocket.Launch(launch.Type, launch.LaunchSpeed, launch.Mission, msgNum)

	return nil
}
