package domain

import "encoding/json"

type Event struct {
	Channel       string
	MessageNumber int
	MessageType   string
	MessageTime   string
	Payload       json.RawMessage
}

type EventHandler interface {
	EventType() string
	Handle(rocket *Rocket, payload json.RawMessage, msgNum int) error
}

type LaunchPayload struct {
	Type        string `json:"type"`
	LaunchSpeed int    `json:"launchSpeed"`
	Mission     string `json:"mission"`
}

type SpeedChangePayload struct {
	By int `json:"by"`
}

type ExplosionPayload struct {
	Reason string `json:"reason"`
}

type MissionChangePayload struct {
	NewMission string `json:"newMission"`
}
