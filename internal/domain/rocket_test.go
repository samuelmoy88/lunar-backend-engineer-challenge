package domain

import (
	"testing"
)

func TestNewRocket(t *testing.T) {
	id := "test-rocket-123"
	rocket := NewRocket(id)

	if rocket.ID != id {
		t.Errorf("expected ID %s, got %s", id, rocket.ID)
	}

	if rocket.ProcessedMsgs == nil {
		t.Error("processedMsgs map should be initialized")
	}
}

func TestRocketLaunch(t *testing.T) {
	rocket := NewRocket("test-id")

	rocket.Launch("Falcon-9", 500, "APOLLO", 1)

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

func TestRocketSpeedIncrease(t *testing.T) {
	rocket := NewRocket("test-id")
	rocket.Launch("Falcon-9", 500, "APOLLO", 1)

	rocket.IncreaseSpeed(100)

	state := rocket.GetState()
	if state.Speed != 600 {
		t.Errorf("expected Speed 600, got %d", state.Speed)
	}
}

func TestRocketSpeedDecrease(t *testing.T) {
	rocket := NewRocket("test-id")
	rocket.Launch("Falcon-9", 500, "APOLLO", 1)

	rocket.DecreaseSpeed(200)

	state := rocket.GetState()
	if state.Speed != 300 {
		t.Errorf("expected Speed 300, got %d", state.Speed)
	}
}

func TestRocketMissionChange_HigherMessageNumber(t *testing.T) {
	rocket := NewRocket("test-id")
	rocket.Launch("Falcon-9", 500, "APOLLO", 1)

	rocket.ChangeMission("ARTEMIS", 5)

	state := rocket.GetState()
	if state.Mission != "ARTEMIS" {
		t.Errorf("expected Mission ARTEMIS, got %s", state.Mission)
	}
}

func TestRocketMissionChange_LowerMessageNumber_ShouldIgnore(t *testing.T) {
	rocket := NewRocket("test-id")
	rocket.Launch("Falcon-9", 500, "APOLLO", 1)
	rocket.ChangeMission("ARTEMIS", 5)

	rocket.ChangeMission("GEMINI", 3)

	state := rocket.GetState()
	if state.Mission != "ARTEMIS" {
		t.Errorf("expected Mission to remain ARTEMIS, got %s", state.Mission)
	}
}

func TestRocketExplosion(t *testing.T) {
	rocket := NewRocket("test-id")
	rocket.Launch("Falcon-9", 500, "APOLLO", 1)

	rocket.Explode("PRESSURE_VESSEL_FAILURE")

	state := rocket.GetState()
	if !state.Exploded {
		t.Error("expected rocket to be exploded")
	}
	if state.ExplosionReason != "PRESSURE_VESSEL_FAILURE" {
		t.Errorf("expected reason PRESSURE_VESSEL_FAILURE, got %s", state.ExplosionReason)
	}
}

func TestRocketExplosion_Idempotent(t *testing.T) {
	rocket := NewRocket("test-id")
	rocket.Launch("Falcon-9", 500, "APOLLO", 1)

	rocket.Explode("PRESSURE_VESSEL_FAILURE")
	rocket.Explode("SOMETHING_ELSE")

	state := rocket.GetState()
	if state.ExplosionReason != "PRESSURE_VESSEL_FAILURE" {
		t.Errorf("expected first explosion reason to be kept, got %s", state.ExplosionReason)
	}
}

func TestRocketHasBeenProcessed(t *testing.T) {
	rocket := NewRocket("test-id")

	if rocket.HasBeenProcessed(1) {
		t.Error("message 1 should not be processed yet")
	}

	rocket.MarkAsProcessed(1)

	if !rocket.HasBeenProcessed(1) {
		t.Error("message 1 should be marked as processed")
	}
}

func TestRocketLaunch_OutOfOrder(t *testing.T) {
	rocket := NewRocket("test-id")

	// Speed increase arrives before launch
	rocket.IncreaseSpeed(100)

	// Launch arrives later
	rocket.Launch("Falcon-9", 500, "APOLLO", 1)

	state := rocket.GetState()
	// Speed should be 100 (from increase) + 500 (from launch) = 600
	if state.Speed != 600 {
		t.Errorf("expected Speed 600 (out-of-order handling), got %d", state.Speed)
	}
}
