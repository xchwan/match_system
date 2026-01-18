package condition

import (
	"github.com/xchwan/match_system/internal/individual"
)

type AndCondition struct {
	conditions []Condition
}

func And(conditions ...Condition) Condition {
	return &AndCondition{conditions: conditions}
}

func (c *AndCondition) Score(a, b individual.Individual) int {
	score := 0
	for _, condition := range c.conditions {
		score += condition.Score(a, b)
	}
	return score
}

type OrCondition struct {
	conditions []Condition
}

func Or(conditions ...Condition) Condition {
	return &OrCondition{conditions: conditions}
}

func (c *OrCondition) Score(a, b individual.Individual) int {
	max := 0
	for _, condition := range c.conditions {
		s := condition.Score(a, b)
		if s > max {
			max = s
		}
	}
	return max
}

type NotCondition struct {
	condition Condition
}

func Not(condition Condition) Condition {
	return &NotCondition{condition: condition}
}

func (c *NotCondition) Score(a, b individual.Individual) int {
	return -c.condition.Score(a, b)
}
