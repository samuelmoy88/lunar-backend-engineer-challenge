package handlers

import (
	"encoding/json"
	"fmt"
	"log/slog"

	"github.com/samuelmoy88/lunar-backend-engineer-challenge/internal/domain"
)

type MissionChangeHandler struct{}

func (h *MissionChangeHandler) EventType() string {
	return "RocketMissionChanged"
}

func (h *MissionChangeHandler) Handle(rocket *domain.Rocket, payload json.RawMessage, msgNum int) error {
	var mission domain.MissionChangePayload
	if err := json.Unmarshal(payload, &mission); err != nil {
		slog.Error("failed to unmarshal mission changed payload", "error", err, "payload", payload)
		return fmt.Errorf("failed to unmarshal mission changed payload: %w", err)
	}

	rocket.ChangeMission(mission.NewMission, msgNum)

	return nil
}
