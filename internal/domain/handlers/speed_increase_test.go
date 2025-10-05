package handlers

import (
	"encoding/json"
	"testing"

	"github.com/samuelmoy88/lunar-backend-engineer-challenge/internal/domain"
)

func TestSpeedIncreaseHandler_EventType(t *testing.T) {
	handler := &SpeedIncreaseHandler{}

	if handler.EventType() != "RocketSpeedIncreased" {
		t.Errorf("expected RocketSpeedIncreased, got %s", handler.EventType())
	}
}

func TestSpeedIncreaseHandler_Handle(t *testing.T) {
	handler := &SpeedIncreaseHandler{}
	rocket := domain.NewRocket("test-id")
	rocket.Launch("Falcon-9", 500, "APOLLO", 1)

	payload := json.RawMessage(`{"by":100}`)

	err := handler.Handle(rocket, payload, 2)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	state := rocket.GetState()
	if state.Speed != 600 {
		t.Errorf("expected Speed 600, got %d", state.Speed)
	}
}

func TestSpeedIncreaseHandler_Handle_MultipleIncreases(t *testing.T) {
	handler := &SpeedIncreaseHandler{}
	rocket := domain.NewRocket("test-id")
	rocket.Launch("Falcon-9", 500, "APOLLO", 1)

	payload1 := json.RawMessage(`{"by":100}`)
	handler.Handle(rocket, payload1, 2)

	payload2 := json.RawMessage(`{"by":200}`)
	handler.Handle(rocket, payload2, 3)

	payload3 := json.RawMessage(`{"by":50}`)
	handler.Handle(rocket, payload3, 4)

	state := rocket.GetState()
	// 500 + 100 + 200 + 50 = 850
	if state.Speed != 850 {
		t.Errorf("expected Speed 850, got %d", state.Speed)
	}
}

func TestSpeedIncreaseHandler_Handle_InvalidPayload(t *testing.T) {
	handler := &SpeedIncreaseHandler{}
	rocket := domain.NewRocket("test-id")

	payload := json.RawMessage(`{"invalid": "json}`)

	err := handler.Handle(rocket, payload, 1)
	if err == nil {
		t.Error("expected error for invalid payload")
	}
}

func TestSpeedIncreaseHandler_Handle_BeforeLaunch(t *testing.T) {
	handler := &SpeedIncreaseHandler{}
	rocket := domain.NewRocket("test-id")

	// Speed increase before launch
	payload := json.RawMessage(`{"by":100}`)
	err := handler.Handle(rocket, payload, 1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	state := rocket.GetState()
	// Should be 0 + 100 = 100
	if state.Speed != 100 {
		t.Errorf("expected Speed 100, got %d", state.Speed)
	}
}
