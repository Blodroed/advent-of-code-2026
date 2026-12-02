package main

import (
	"fmt"
	"os"
)

// r,o,y,g,b,v
// ^
// 6,1,2,3,4,5

// r,o,y,g,b,v
//   ^
// 5,6,1,2,3,4

var road = "roygbv"

// var testInput = "groovyyoyo"

func main() {
	testInput, err := readTxtInput("input.txt")
	if err != nil {
		fmt.Printf("Could not read file: %s", err)
		return
	}

	// part 1
	i := 0
	l := 0
	for _, input := range testInput {
		if byte(input) == road[i] {
			l += 6
			continue
		}

		for byte(input) != road[i] {
			i = (i + 1) % (len(road))
			l++
		}
	}

	fmt.Printf("Part 1 walked: %d\n", l)

	// part 2
	i = 0
	l = 0
	rearr := rearrangeInput(testInput)
	for _, input := range rearr {
		if byte(input) == road[i] {
			l += 6
			continue
		}

		for byte(input) != road[i] {
			i = (i + 1) % (len(road))
			l++
		}
	}

	fmt.Printf("Part 2 walked: %d", l)
}

func readTxtInput(filename string) (string, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

// rearrangeInput rearranges the input string so that the program makes the robot take the longest road
func rearrangeInput(input string) string {
	counts := make(map[rune]int)
	for _, c := range input {
		counts[c]++
	}

	rearranged := make([]rune, 0)
	i := 0
	for len(rearranged) != len(input) {
		// reduce the rune count for the furthest and append that rune, aka the same i rune in the road
		if counts[rune(road[i])] != 0 {
			counts[rune(road[i])]--
			rearranged = append(rearranged, rune(road[i]))
			continue
		}

		// set i to the furthest rune in road if it exist in the counts
		j := i
		for {
			x := (j + len(road)) % len(road)
			if counts[rune(road[x])] != 0 {
				i = x
				break
			}
			j += 5
		}

	}

	return string(rearranged)
}
