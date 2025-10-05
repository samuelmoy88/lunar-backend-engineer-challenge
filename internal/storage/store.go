package storage

import (
	"fmt"
	"log/slog"
	"sort"
	"sync"

	"github.com/samuelmoy88/lunar-backend-engineer-challenge/internal/domain"
	"github.com/samuelmoy88/lunar-backend-engineer-challenge/internal/domain/handlers"
)

type Store struct {
	rockets   map[string]*domain.Rocket
	handlers  map[string]domain.EventHandler
	eventChan chan domain.Event
	mu        sync.RWMutex
	logger    *slog.Logger
}

const (
	workers = 10
)

func NewStore(logger *slog.Logger) *Store {
	s := &Store{
		rockets:   map[string]*domain.Rocket{},
		handlers:  map[string]domain.EventHandler{},
		eventChan: make(chan domain.Event, 1000),
		logger:    logger,
	}
	s.registerEventHandler(&handlers.LaunchHandler{})
	s.registerEventHandler(&handlers.SpeedIncreaseHandler{})
	s.registerEventHandler(&handlers.SpeedDecreaseHandler{})
	s.registerEventHandler(&handlers.MissionChangeHandler{})
	s.registerEventHandler(&handlers.RocketExplodeHandler{})

	for i := range workers {
		go s.processEvents(i)
	}

	return s
}

func (s *Store) registerEventHandler(handler domain.EventHandler) {
	s.handlers[handler.EventType()] = handler
}

func (s *Store) processEvents(workerID int) {
	for event := range s.eventChan {
		if err := s.handleEvent(event); err != nil {
			s.logger.Error("failed to process event",
				"worker", workerID,
				"channel", event.Channel,
				"messageType", event.MessageType,
				"error", err,
			)
		}
	}
}

func (s *Store) ProcessEvent(event domain.Event) error {
	select {
	case s.eventChan <- event:
		return nil
	default:
		return fmt.Errorf("event queue full")
	}
}

func (s *Store) handleEvent(event domain.Event) error {
	s.mu.Lock()
	rocket, exists := s.rockets[event.Channel]
	if !exists {
		rocket = domain.NewRocket(event.Channel)
		s.rockets[rocket.ID] = rocket
		s.logger.Info("created new rocket", "channel", rocket.ID)
	}
	s.mu.Unlock()

	// check for duplicates
	if rocket.HasBeenProcessed(event.MessageNumber) {
		s.logger.Debug("duplicate message ignored", "channel", event.Channel, "messageNumber", event.MessageNumber)
		return nil
	}

	// find the respective handler
	handler, ok := s.handlers[event.MessageType]
	if !ok {
		slog.Error("unknown event type", "event", event.MessageType)
		return fmt.Errorf("unknown event type: %s", event.MessageType)
	}

	// process event
	if err := handler.Handle(rocket, event.Payload, event.MessageNumber); err != nil {
		slog.Error("handling event", "error", err, "event", event)
		return fmt.Errorf("failed to handle event: %w", err)
	}

	// mark as processed
	rocket.MarkAsProcessed(event.MessageNumber)

	s.logger.Info("event processed",
		"channel", event.Channel,
		"messageType", event.MessageType,
		"messageNumber", event.MessageNumber,
	)

	return nil
}

func (s *Store) GetRocket(id string) (domain.RocketState, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	rocket, exists := s.rockets[id]
	if !exists {
		return domain.RocketState{}, false
	}

	return rocket.GetState(), true
}

func (s *Store) ListRockets() []domain.RocketState {
	s.mu.RLock()
	defer s.mu.RUnlock()

	rockets := make([]domain.RocketState, 0, len(s.rockets))
	for _, rocket := range s.rockets {
		rockets = append(rockets, rocket.GetState())
	}
	sort.Slice(rockets, func(i, j int) bool {
		return rockets[i].Speed > rockets[j].Speed
	})

	return rockets
}
