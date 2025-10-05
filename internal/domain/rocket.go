package domain

import (
	"sync"
)

type Rocket struct {
	ID              string
	Type            string
	Speed           int
	Mission         string
	Exploded        bool
	ExplosionReason string
	ProcessedMsgs   map[int]bool
	msgNum          int
	mu              sync.RWMutex
}

func NewRocket(id string) *Rocket {
	return &Rocket{
		ID:            id,
		ProcessedMsgs: make(map[int]bool),
	}
}

// Launch initializes the rocket with launch parameters
func (r *Rocket) Launch(rocketType string, speed int, mission string, messageNum int) {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.Type = rocketType
	r.Speed += speed
	r.Mission = mission
	r.msgNum = messageNum
}

// IncreaseSpeed adds to the current speed
func (r *Rocket) IncreaseSpeed(delta int) {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.Speed += delta
}

// DecreaseSpeed subtracts from the current speed
func (r *Rocket) DecreaseSpeed(delta int) {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.Speed -= delta
}

// Explode marks the rocket as exploded
func (r *Rocket) Explode(reason string) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if !r.Exploded {
		r.Exploded = true
		r.ExplosionReason = reason
	}
}

// ChangeMission updates the mission
func (r *Rocket) ChangeMission(newMission string, msgNum int) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if msgNum > r.msgNum {
		r.Mission = newMission
		r.msgNum = msgNum
	}
}

func (r *Rocket) HasBeenProcessed(messageNum int) bool {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.ProcessedMsgs[messageNum]
}

func (r *Rocket) MarkAsProcessed(messageNum int) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	r.ProcessedMsgs[messageNum] = true
}

func (r *Rocket) GetState() RocketState {
	r.mu.RLock()
	defer r.mu.RUnlock()

	return RocketState{
		ID:              r.ID,
		Type:            r.Type,
		Speed:           r.Speed,
		Mission:         r.Mission,
		Exploded:        r.Exploded,
		ExplosionReason: r.ExplosionReason,
	}
}

// RocketState is a read-only snapshot of a rocket's state
type RocketState struct {
	ID              string `json:"id"`
	Type            string `json:"type"`
	Speed           int    `json:"speed"`
	Mission         string `json:"mission"`
	Exploded        bool   `json:"exploded"`
	ExplosionReason string `json:"explosionReason,omitempty"`
}
