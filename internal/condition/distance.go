package condition

import "github.com/xchwan/match_system/internal/individual"

type DistanceCondition struct{}

func Distance() Condition {
	return &DistanceCondition{}
}

func (c *DistanceCondition) Score(a, b individual.Individual) int {
	dx := a.Coord.X - b.Coord.X
	dy := a.Coord.Y - b.Coord.Y
	dist := dx*dx + dy*dy
	return 100 - (dist * 100 / 10000) // 越近分數越高
}
