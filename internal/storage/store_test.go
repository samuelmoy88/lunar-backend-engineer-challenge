package storage

import (
	"encoding/json"
	"log/slog"
	"os"
	"testing"

	"github.com/samuelmoy88/lunar-backend-engineer-challenge/internal/domain"
)

func TestStore_ProcessEvent_CreateRocket(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	store := NewStore(logger)

	event := domain.Event{
		Channel:       "test-channel",
		MessageNumber: 1,
		MessageType:   "RocketLaunched",
		Payload:       json.RawMessage(`{"type":"Falcon-9","launchSpeed":500,"mission":"APOLLO"}`),
	}

	err := store.ProcessEvent(event)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestStore_ProcessEvent_Duplicate(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	store := NewStore(logger)

	event := domain.Event{
		Channel:       "test-channel",
		MessageNumber: 1,
		MessageType:   "RocketLaunched",
		Payload:       json.RawMessage(`{"type":"Falcon-9","launchSpeed":500,"mission":"APOLLO"}`),
	}

	// Process once
	store.ProcessEvent(event)

	// Process duplicate
	err := store.ProcessEvent(event)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestStore_ListRockets_Sorting(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	store := NewStore(logger)

	// Create rockets with different speeds
	events := []domain.Event{
		{
			Channel:       "rocket-1",
			MessageNumber: 1,
			MessageType:   "RocketLaunched",
			Payload:       json.RawMessage(`{"type":"Falcon-9","launchSpeed":300,"mission":"APOLLO"}`),
		},
		{
			Channel:       "rocket-2",
			MessageNumber: 1,
			MessageType:   "RocketLaunched",
			Payload:       json.RawMessage(`{"type":"Saturn-V","launchSpeed":800,"mission":"ARTEMIS"}`),
		},
		{
			Channel:       "rocket-3",
			MessageNumber: 1,
			MessageType:   "RocketLaunched",
			Payload:       json.RawMessage(`{"type":"Atlas","launchSpeed":500,"mission":"GEMINI"}`),
		},
	}

	for _, event := range events {
		store.handleEvent(event) // I'm using handleEvent directly for synchronous testing
	}

	rockets := store.ListRockets()

	if len(rockets) != 3 {
		t.Fatalf("expected 3 rockets, got %d", len(rockets))
	}

	// Should be sorted by speed descending (fastest first)
	if rockets[0].Speed != 800 {
		t.Errorf("expected first rocket speed 800, got %d", rockets[0].Speed)
	}
	if rockets[1].Speed != 500 {
		t.Errorf("expected second rocket speed 500, got %d", rockets[1].Speed)
	}
	if rockets[2].Speed != 300 {
		t.Errorf("expected third rocket speed 300, got %d", rockets[2].Speed)
	}
}
