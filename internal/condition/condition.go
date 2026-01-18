package condition

import "github.com/xchwan/match_system/internal/individual"

type Condition interface {
	Score(a, b individual.Individual) int
}
