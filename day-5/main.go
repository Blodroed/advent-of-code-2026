package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

/*
	Calculator rules:
	[x] append value x
	[*x] multiply value by x
	[/x] divide value by x rounded down
	[a->b] replaces all a with b
	[oct] octal representation of the number
	[bksp] remove the rightmost value

	Step 0: Initialize sum 0
	Step 1: find all permutations of 3 inputs
	Step 2a: do actions for each permutation
	Step 2b: record value if distinct
	Step 3: sum distinct values
*/

// var testInput = "[9] [*9] [/2] [1->9] [oct] [bksp]"

func main() {
	data, err := os.ReadFile("input.txt")
	if err != nil {
		fmt.Println("could not read file")
		panic(err)
	}
	input := strings.TrimSpace(string(data))

	fmt.Println("Part 1: ", part1(input))
	fmt.Println("Part 2: ", part2(input))
}

func part1(input string) int {
	actions := inputToActions(input)
	perms := permutationsOf3(actions)

	seen := make(map[int]bool, 0)
	sum := 0

	for _, line := range perms {
		result := 0
		for _, action := range line {
			result = apply(result, action)
		}

		if !seen[result] {
			seen[result] = true
			sum += result
		}
	}

	return sum
}

// ---- PART 2 ----
const maxValue = 9999 // largest number with 4 digits

func part2(input string) int {
	actions := inputToActions(input)
	seen := make(map[int]bool)

	explore(0, actions, seen)

	sum := 0
	for n := range seen {
		sum += n
	}

	return sum
}

func explore(current int, actions []string, seen map[int]bool) {
	for _, action := range actions {
		// Stop condition: the action is not allowed on this number
		if !canApply(current, action) {
			continue
		}

		next := apply(current, action)

		// Stop condition: already explored
		if seen[next] {
			continue
		}
		seen[next] = true

		explore(next, actions, seen)
	}
}

// canApply holds the stop condition for each action
func canApply(n int, action string) bool {
	switch {
	case action == "oct":
		return n < 4096 // 4096 is 10000 in octal
	case action == "bksp":
		return n > 0
	case strings.Contains(action, "->"):
		a, _, _ := strings.Cut(action, "->")
		return strings.Contains(strconv.Itoa(n), a)
	case strings.HasPrefix(action, "*"):
		return apply(n, action) <= maxValue
	case strings.HasPrefix(action, "/"):
		return n > 0
	default: // plain number
		return apply(n, action) <= maxValue
	}
}

// ---- Helpers ----
func inputToActions(input string) []string {
	removeBrackets := strings.NewReplacer("[", "", "]", "")
	removed := removeBrackets.Replace(input)

	return strings.Split(removed, " ")
}

func permutationsOf3(actions []string) [][]string {
	var result [][]string

	for _, a := range actions {
		result = append(result, []string{a})
		for _, b := range actions {
			result = append(result, []string{a, b})
			for _, c := range actions {
				result = append(result, []string{a, b, c})
			}
		}
	}

	return result
}

// ---- Calculator Actions ----
func apply(n int, action string) int {
	switch {
	case action == "oct":
		return mustAtoi(strconv.FormatInt(int64(n), 8))
	case action == "bksp":
		return n / 10
	case strings.Contains(action, "->"):
		a, b, _ := strings.Cut(action, "->")
		return mustAtoi(strings.ReplaceAll(strconv.Itoa(n), a, b))
	case strings.HasPrefix(action, "*"):
		return n * mustAtoi(action[1:])
	case strings.HasPrefix(action, "/"):
		return n / mustAtoi(action[1:])
	default: // plain number
		return mustAtoi(strconv.Itoa(n) + action)
	}
}

func mustAtoi(s string) int {
	n, err := strconv.Atoi(s)
	if err != nil {
		panic(err)
	}
	return n
}
