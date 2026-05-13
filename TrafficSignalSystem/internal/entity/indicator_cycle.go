package entity

type IndicatorCycle struct {
	Cycle []IndicatorConfig
}

func (c *IndicatorCycle) GetDirection(current int) *IndicatorConfig {
	for _, config := range c.Cycle {
		if config.DirectionID == current {
			return &config
		}
	}
	return nil
}

func (c *IndicatorCycle) GetNextDirection(current int) *IndicatorConfig {
	if current == -1 {
		return &c.Cycle[0]
	}

	var nextId int = -1
	for i, config := range c.Cycle {
		if config.DirectionID == current {
			nextId = i + 1
			break
		}
	}
	return &c.Cycle[nextId%len(c.Cycle)]
}
