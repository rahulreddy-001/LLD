package entity

import "time"

type IndicatorColor string

var (
	RED    IndicatorColor = "red"
	GREEN  IndicatorColor = "green"
	YELLOW IndicatorColor = "yellow"
)

func (c IndicatorColor) String() string {
	switch c {
	case RED:
		return "RED"
	case GREEN:
		return "GREEN"
	case YELLOW:
		return "YELLOW"
	default:
		return ""
	}
}

type IndicatorState struct {
	DirectionID int
	ActiveColor IndicatorColor
}

type ArchivedState struct {
	DirectionID   int
	TimeRemaining time.Duration
}
