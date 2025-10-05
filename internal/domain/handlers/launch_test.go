package handlers

import (
	"encoding/json"
	"testing"

	"github.com/samuelmoy88/lunar-backend-engineer-challenge/internal/domain"
)

func TestLaunchHandler_EventType(t *testing.T) {
	handler := &LaunchHandler{}

	if handler.EventType() != "RocketLaunched" {
		t.Errorf("expected RocketLaunched, got %s", handler.EventType())
	}
}

func TestLaunchHandler_Handle(t *testing.T) {
	handler := &LaunchHandler{}
	rocket := domain.NewRocket("test-id")

	payload := json.RawMessage(`{"type":"Falcon-9","launchSpeed":500,"mission":"APOLLO"}`)

	err := handler.Handle(rocket, payload, 1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	state := rocket.GetState()
	if state.Type != "Falcon-9" {
		t.Errorf("expected Type Falcon-9, got %s", state.Type)
	}
	if state.Speed != 500 {
		t.Errorf("expected Speed 500, got %d", state.Speed)
	}
	if state.Mission != "APOLLO" {
		t.Errorf("expected Mission APOLLO, got %s", state.Mission)
	}
}

func TestLaunchHandler_Handle_InvalidPayload(t *testing.T) {
	handler := &LaunchHandler{}
	rocket := domain.NewRocket("test-id")

	payload := json.RawMessage(`{"invalid": "json"`)

	err := handler.Handle(rocket, payload, 1)
	if err == nil {
		t.Error("expected error for invalid payload")
	}
}
