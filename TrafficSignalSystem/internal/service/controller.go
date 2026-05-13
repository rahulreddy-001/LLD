package service

import (
	"fmt"
	"sync"
	"time"
	"tss/internal/entity"
)

type Controller struct {
	ID                  int
	indicatorCycle      *entity.IndicatorCycle
	vechileCounterStore *entity.VechileCounterStore
	intersectionState   *entity.IntersectionState
}

func NewController(intersectionID int) *Controller {
	indicatorCycle := &entity.IndicatorCycle{
		Cycle: []entity.IndicatorConfig{
			{
				DirectionID:    1,
				DirectionName:  "NORTH",
				GreenDuration:  time.Second * time.Duration(5),
				YellowDuration: time.Second * time.Duration(5),
				SkipDuration:   time.Second * time.Duration(10),
			},
			{
				DirectionID:    2,
				DirectionName:  "EAST",
				GreenDuration:  time.Second * time.Duration(5),
				YellowDuration: time.Second * time.Duration(5),
				SkipDuration:   time.Second * time.Duration(10),
			},
			{
				DirectionID:    3,
				DirectionName:  "SOUTH",
				GreenDuration:  time.Second * time.Duration(30),
				YellowDuration: time.Second * time.Duration(5),
				SkipDuration:   time.Second * time.Duration(10),
			},
			{
				DirectionID:    4,
				DirectionName:  "WEST",
				GreenDuration:  time.Second * time.Duration(30),
				YellowDuration: time.Second * time.Duration(5),
				SkipDuration:   time.Second * time.Duration(10),
			},
		},
	}

	vechileCounterStore := entity.NewVechileCounterStore()

	indicatorStates := []entity.IndicatorState{}
	for _, indicator := range indicatorCycle.Cycle {
		indicatorStates = append(indicatorStates, entity.IndicatorState{
			DirectionID: indicator.DirectionID,
			ActiveColor: entity.RED,
		})
	}

	intersectionState := &entity.IntersectionState{
		M:               &sync.Mutex{},
		ID:              intersectionID,
		ActiveDirection: indicatorCycle.GetNextDirection(-1).DirectionID,
		IndicatorStates: indicatorStates,
		NextStateAt:     time.Now(),
	}

	return &Controller{
		ID:                  intersectionID,
		indicatorCycle:      indicatorCycle,
		vechileCounterStore: vechileCounterStore,
		intersectionState:   intersectionState,
	}
}

func (c *Controller) LogState() {
	fmt.Print("\033[H\033[2J")
	isEmergency := false
	if c.intersectionState.ArchivedState != nil {
		isEmergency = true
	}
	fmt.Println("Intersection: ", c.ID, "| TimeLeft: ", int(c.intersectionState.GetTimeLeft().Seconds())+1, " | IsEmergency: ", isEmergency)
	for _, state := range c.intersectionState.IndicatorStates {
		direction := c.indicatorCycle.GetDirection(state.DirectionID)
		fmt.Printf("Direction: %5s | Color: %8s \n",
			direction.DirectionName,
			state.ActiveColor.String(),
		)
	}
}

func (c *Controller) Start() {
	ticker := time.NewTicker(time.Second)
	defer func() {
		ticker.Stop()
	}()
	for range ticker.C {
		c.LogState()
		c.CheckDirection()
	}
}

func (c *Controller) CheckEmergencyIntrrupt(directionID int, duration time.Duration) {
	istate := c.intersectionState
	current := c.indicatorCycle.GetDirection(istate.ActiveDirection)
	next := c.indicatorCycle.GetNextDirection(istate.ActiveDirection)
	if current.DirectionID == directionID {
		return
	}

	currentIndicator, currentState, timeLeft := istate.ActiveDirection, istate.GetState(istate.ActiveDirection), istate.GetTimeLeft()
	if currentState != entity.GREEN || timeLeft <= current.SkipDuration {
		timeLeft = 0
	}

	if timeLeft == 0 {
		currentIndicator = next.DirectionID
		timeLeft = next.GreenDuration
	}

	astate := &entity.ArchivedState{
		DirectionID:   currentIndicator,
		TimeRemaining: timeLeft,
	}
	estate := &entity.ArchivedState{
		DirectionID:   directionID,
		TimeRemaining: duration,
	}

	istate.SetEmergencyState(estate)
	istate.SetArchivedState(astate)

}

func (c *Controller) CheckDirection() {
	istate := c.intersectionState
	if !istate.CanSwitchState() {
		return
	}

	current := c.indicatorCycle.GetDirection(istate.ActiveDirection)
	next := c.indicatorCycle.GetNextDirection(istate.ActiveDirection)

	eState := istate.EmergencyState
	aState := istate.ArchivedState
	if eState != nil {
		istate.SetState(current.DirectionID, entity.RED)
		istate.SetState(eState.DirectionID, entity.GREEN)
		istate.SetNextStateAt(time.Now().Add(eState.TimeRemaining))
		istate.SetEmergencyState(nil)
		return
	}
	if aState != nil {
		istate.SetState(current.DirectionID, entity.RED)
		istate.SetState(aState.DirectionID, entity.GREEN)
		istate.SetNextStateAt(time.Now().Add(aState.TimeRemaining))
		istate.SetArchivedState(nil)
		return
	}

	switch istate.GetState(istate.ActiveDirection) {
	case entity.RED:
		istate.SetState(current.DirectionID, entity.GREEN)
		istate.SetNextStateAt(time.Now().Add(current.GreenDuration))
	case entity.GREEN:
		istate.SetState(current.DirectionID, entity.YELLOW)
		istate.SetNextStateAt(time.Now().Add(current.YellowDuration))
	case entity.YELLOW:
		istate.SetState(current.DirectionID, entity.RED)
		istate.SetState(next.DirectionID, entity.GREEN)
		istate.SetNextStateAt(time.Now().Add(next.GreenDuration))
	}
}
