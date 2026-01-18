package main

import (
	"fmt"
	"github.com/xchwan/match_system/internal/individual"
	"github.com/xchwan/match_system/internal/input"
	"github.com/xchwan/match_system/internal/matcher"
)

func main() {

	cond, num := input.GetConditionFromUser()

	people := individual.GenerateBatch(num)

	fmt.Println("產生indivials資料:")
	for _, p := range people {
		fmt.Println(p)
	}
	fmt.Println("開始配對:")

	matcher := matcher.Matcher{Condition: cond}
	results := matcher.Match(people)

	for _, r := range results {
		fmt.Println(r)
	}
}
