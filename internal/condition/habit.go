package condition

import "github.com/xchwan/match_system/internal/individual"

type HabitCondition struct{}

func Habits() Condition {
	return &HabitCondition{}
}
func (c *HabitCondition) Score(a, b individual.Individual) int {
	set := make(map[string]struct{})
	for _, h := range a.Habits {
		set[h] = struct{}{}
	}
	score := 0
	for _, h := range b.Habits {
		if _, ok := set[h]; ok {
			score += 10
		}
	}
	return score
}
