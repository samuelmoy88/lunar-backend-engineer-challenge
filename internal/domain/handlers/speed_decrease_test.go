// internal/domain/handlers/speed_decrease_test.go
package handlers

import (
	"encoding/json"
	"testing"

	"github.com/samuelmoy88/lunar-backend-engineer-challenge/internal/domain"
)

func TestSpeedDecreaseHandler_EventType(t *testing.T) {
	handler := &SpeedDecreaseHandler{}

	if handler.EventType() != "RocketSpeedDecreased" {
		t.Errorf("expected RocketSpeedDecreased, got %s", handler.EventType())
	}
}

func TestSpeedDecreaseHandler_Handle(t *testing.T) {
	handler := &SpeedDecreaseHandler{}
	rocket := domain.NewRocket("test-id")
	rocket.Launch("Falcon-9", 500, "APOLLO", 1)

	payload := json.RawMessage(`{"by":100}`)

	err := handler.Handle(rocket, payload, 2)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	state := rocket.GetState()
	if state.Speed != 400 {
		t.Errorf("expected Speed 400, got %d", state.Speed)
	}
}

func TestSpeedDecreaseHandler_Handle_MultipleDecreases(t *testing.T) {
	handler := &SpeedDecreaseHandler{}
	rocket := domain.NewRocket("test-id")
	rocket.Launch("Falcon-9", 1000, "APOLLO", 1)

	payload1 := json.RawMessage(`{"by":100}`)
	handler.Handle(rocket, payload1, 2)

	payload2 := json.RawMessage(`{"by":200}`)
	handler.Handle(rocket, payload2, 3)

	payload3 := json.RawMessage(`{"by":50}`)
	handler.Handle(rocket, payload3, 4)

	state := rocket.GetState()
	// 1000 - 100 - 200 - 50 = 650
	if state.Speed != 650 {
		t.Errorf("expected Speed 650, got %d", state.Speed)
	}
}

func TestSpeedDecreaseHandler_Handle_CanGoNegative(t *testing.T) {
	handler := &SpeedDecreaseHandler{}
	rocket := domain.NewRocket("test-id")
	rocket.Launch("Falcon-9", 100, "APOLLO", 1)

	payload := json.RawMessage(`{"by":200}`)
	err := handler.Handle(rocket, payload, 2)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	state := rocket.GetState()
	if state.Speed != -100 {
		t.Errorf("expected Speed -100, got %d", state.Speed)
	}
}

func TestSpeedDecreaseHandler_Handle_InvalidPayload(t *testing.T) {
	handler := &SpeedDecreaseHandler{}
	rocket := domain.NewRocket("test-id")

	payload := json.RawMessage(`{"invalid": "json}`)

	err := handler.Handle(rocket, payload, 1)
	if err == nil {
		t.Error("expected error for invalid payload")
	}
}

func TestSpeedDecreaseHandler_Handle_MixedWithIncrease(t *testing.T) {
	increaseHandler := &SpeedIncreaseHandler{}
	decreaseHandler := &SpeedDecreaseHandler{}
	rocket := domain.NewRocket("test-id")
	rocket.Launch("Falcon-9", 500, "APOLLO", 1)

	// Increase by 200
	payload1 := json.RawMessage(`{"by":200}`)
	increaseHandler.Handle(rocket, payload1, 2)

	// Decrease by 100
	payload2 := json.RawMessage(`{"by":100}`)
	decreaseHandler.Handle(rocket, payload2, 3)

	// Increase by 50
	payload3 := json.RawMessage(`{"by":50}`)
	increaseHandler.Handle(rocket, payload3, 4)

	state := rocket.GetState()
	// 500 + 200 - 100 + 50 = 650
	if state.Speed != 650 {
		t.Errorf("expected Speed 650, got %d", state.Speed)
	}
}
