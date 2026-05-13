package entity

import "time"

type IndicatorConfig struct {
	DirectionID    int
	DirectionName  string
	GreenDuration  time.Duration
	YellowDuration time.Duration
	SkipDuration   time.Duration
}
