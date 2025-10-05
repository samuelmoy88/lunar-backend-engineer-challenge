package handlers

import (
	"encoding/json"
	"testing"

	"github.com/samuelmoy88/lunar-backend-engineer-challenge/internal/domain"
)

func TestExplosionHandler_EventType(t *testing.T) {
	handler := &RocketExplodeHandler{}

	if handler.EventType() != "RocketExploded" {
		t.Errorf("expected RocketExploded, got %s", handler.EventType())
	}
}

func TestExplosionHandler_Handle(t *testing.T) {
	handler := &RocketExplodeHandler{}
	rocket := domain.NewRocket("test-id")
	rocket.Launch("Falcon-9", 500, "APOLLO", 1)

	payload := json.RawMessage(`{"reason":"PRESSURE_VESSEL_FAILURE"}`)

	err := handler.Handle(rocket, payload, 2)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	state := rocket.GetState()
	if !state.Exploded {
		t.Error("expected rocket to be exploded")
	}
	if state.ExplosionReason != "PRESSURE_VESSEL_FAILURE" {
		t.Errorf("expected reason PRESSURE_VESSEL_FAILURE, got %s", state.ExplosionReason)
	}
}

func TestExplosionHandler_Handle_Idempotent(t *testing.T) {
	handler := &RocketExplodeHandler{}
	rocket := domain.NewRocket("test-id")
	rocket.Launch("Falcon-9", 500, "APOLLO", 1)

	// First explosion
	payload1 := json.RawMessage(`{"reason":"PRESSURE_VESSEL_FAILURE"}`)
	handler.Handle(rocket, payload1, 2)

	// Second explosion (duplicate or different reason)
	payload2 := json.RawMessage(`{"reason":"STRUCTURAL_FAILURE"}`)
	handler.Handle(rocket, payload2, 3)

	state := rocket.GetState()
	// Should keep first explosion reason
	if state.ExplosionReason != "PRESSURE_VESSEL_FAILURE" {
		t.Errorf("expected first explosion reason to be kept, got %s", state.ExplosionReason)
	}
}

func TestExplosionHandler_Handle_InvalidPayload(t *testing.T) {
	handler := &RocketExplodeHandler{}
	rocket := domain.NewRocket("test-id")

	payload := json.RawMessage(`{"invalid": "json}`)

	err := handler.Handle(rocket, payload, 1)
	if err == nil {
		t.Error("expected error for invalid payload")
	}
}

func TestExplosionHandler_Handle_BeforeLaunch(t *testing.T) {
	handler := &RocketExplodeHandler{}
	rocket := domain.NewRocket("test-id")

	// Explosion before launch (edge case)
	payload := json.RawMessage(`{"reason":"LAUNCH_PAD_ACCIDENT"}`)
	err := handler.Handle(rocket, payload, 1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	state := rocket.GetState()
	if !state.Exploded {
		t.Error("expected rocket to be exploded")
	}
}
