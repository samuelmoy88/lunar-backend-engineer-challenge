// internal/domain/handlers/mission_change_test.go
package handlers

import (
	"encoding/json"
	"testing"

	"github.com/samuelmoy88/lunar-backend-engineer-challenge/internal/domain"
)

func TestMissionChangeHandler_Handle(t *testing.T) {
	handler := &MissionChangeHandler{}
	rocket := domain.NewRocket("test-id")
	rocket.Launch("Falcon-9", 500, "APOLLO", 1)

	payload := json.RawMessage(`{"newMission":"ARTEMIS"}`)

	err := handler.Handle(rocket, payload, 5)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	state := rocket.GetState()
	if state.Mission != "ARTEMIS" {
		t.Errorf("expected Mission ARTEMIS, got %s", state.Mission)
	}
}

func TestMissionChangeHandler_Handle_OutOfOrder(t *testing.T) {
	handler := &MissionChangeHandler{}
	rocket := domain.NewRocket("test-id")
	// Applying message #1
	rocket.Launch("Falcon-9", 500, "APOLLO", 1)

	// Apply mission change with message #5
	payload1 := json.RawMessage(`{"newMission":"ARTEMIS"}`)
	handler.Handle(rocket, payload1, 5)

	// Try to apply older mission change with message #3
	payload2 := json.RawMessage(`{"newMission":"GEMINI"}`)
	handler.Handle(rocket, payload2, 3)

	state := rocket.GetState()
	// Should keep ARTEMIS (from message #5)
	if state.Mission != "ARTEMIS" {
		t.Errorf("expected Mission ARTEMIS, got %s", state.Mission)
	}
}
