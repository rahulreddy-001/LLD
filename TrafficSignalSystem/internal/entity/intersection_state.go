package entity

import (
	"sync"
	"time"
)

type IntersectionState struct {
	M               *sync.Mutex
	ID              int
	ActiveDirection int
	IndicatorStates []IndicatorState
	NextStateAt     time.Time

	EmergencyState *ArchivedState
	ArchivedState  *ArchivedState
}

func (is *IntersectionState) SetNextStateAt(t time.Time) {
	is.M.Lock()
	defer is.M.Unlock()

	is.NextStateAt = t
}

func (is *IntersectionState) GetTimeLeft() time.Duration {
	is.M.Lock()
	defer is.M.Unlock()

	return time.Until(is.NextStateAt)
}

func (is *IntersectionState) CanSwitchState() bool {
	is.M.Lock()
	defer is.M.Unlock()

	return time.Until(is.NextStateAt) <= 0 || is.EmergencyState != nil
}

func (is *IntersectionState) SetState(direction int, activeColor IndicatorColor) {
	is.M.Lock()
	defer is.M.Unlock()

	is.ActiveDirection = direction
	for i, indicator := range is.IndicatorStates {
		if direction == indicator.DirectionID {
			is.IndicatorStates[i].ActiveColor = activeColor
		}
	}
}

func (is *IntersectionState) GetState(direction int) IndicatorColor {
	is.M.Lock()
	defer is.M.Unlock()

	for i, indicator := range is.IndicatorStates {
		if direction == indicator.DirectionID {
			return is.IndicatorStates[i].ActiveColor
		}
	}
	return RED
}

func (is *IntersectionState) SetEmergencyState(s *ArchivedState) {
	is.EmergencyState = s
}

func (is *IntersectionState) SetArchivedState(s *ArchivedState) {
	is.ArchivedState = s
}
