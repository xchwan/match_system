package matcher

import (
	"fmt"
	"github.com/xchwan/match_system/internal/condition"
	"github.com/xchwan/match_system/internal/individual"
	"math"
)

type Matcher struct {
	Condition condition.Condition
}

func (m *Matcher) Match(people []individual.Individual) []MatchResult {
	results := make([]MatchResult, 0, len(people)/2+1)
	ispaired := make(map[int]bool)

	for _, a := range people {
		if ispaired[a.ID] {
			continue
		}
		bestScore := -math.MaxInt
		var bestMatch *individual.Individual

		for i, b := range people {
			if a.ID == b.ID {
				continue
			}

			score := m.Condition.Score(a, b)

			if score > bestScore || (score == bestScore && bestMatch.ID > b.ID) {
				bestScore = score
				bestMatch = &people[i]
			}
		}

		if bestMatch != nil {
			ispaired[a.ID] = true
			ispaired[bestMatch.ID] = true
			results = append(results, MatchResult{A: a, B: *bestMatch, Score: bestScore})
		}
	}
	return results
}

type MatchResult struct {
	A, B  individual.Individual
	Score int
}

func (r MatchResult) String() string {
	return fmt.Sprintf("%s\n%s\nScore: %d\n===\n", r.A, r.B, r.Score)
}
