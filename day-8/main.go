package main

import (
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
)

/*var testInput = `
Seed: abcde
Password start: 60
Password length: 8
`*/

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

func part1(input string) string {
	seed, start, length := parseInput(input)

	for i := 0; len(seed) < start+length; i++ {
		bite := []rune(seed[i : i+(1+i)])
		slices.Reverse(bite)
		seed += string(bite)
	}

	return seed[start-1 : start+length-1]
}

func part2(input string) string {
	seed, start, length := parseInput(input)
	start += 100000000000000
	seedlen := len(seed)

	for i := 0; seedlen < start+length; i++ {
		bite := []rune(seed[0 : i+(1+i)])
		slices.Reverse(bite)
		seed += string(bite)

		seed = seed[0:]
		seedlen += len(bite)
	}

	return seed[start-1 : start+length-1]
}

func parseInput(input string) (string, int, int) {
	lines := strings.Split(strings.TrimSpace(input), "\n")
	seed := strings.TrimPrefix(lines[0], "Seed: ")
	start, _ := strconv.Atoi(strings.TrimPrefix(lines[1], "Password start: "))
	length, _ := strconv.Atoi(strings.TrimPrefix(lines[2], "Password length: "))
	return seed, start, length
}
