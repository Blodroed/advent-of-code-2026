package main

import (
	"cmp"
	"fmt"
	"maps"
	"os"
	"slices"
	"strconv"
	"strings"
)

// contraptions, gizmos, apparatuses
// apparatuses, gizmos, contraptions

// thingamabobs, ,thingamajigs, screws
// thingamajig, thingamabob, screw

/*var testInput = []int{
	57, 57, 55, 57, 76, 78, 57, 45, 43, 78, 43, 76, 43, 78, 57, 45, 57, 76, 43, 43, 76,
}*/

func main() {
	fmt.Println("Processing input...")
	input, err := readTxtToInts("input.txt")
	if err != nil {
		fmt.Println("Error reading input:", err)
		return
	}

	top3 := top3Ids(input)
	fmt.Printf("Top 3 IDs: %v\n", top3)
	answer := top3[0] * top3[1] * top3[2]
	fmt.Printf("Multiplication of top 3 IDs: %v\n", answer)

	bottom3 := bottom3Ids(input)
	fmt.Printf("Bottom 3 IDs: %v\n", bottom3)
	answerBottom := bottom3[0] * bottom3[1] * bottom3[2]
	fmt.Printf("Multiplication of bottom 3 IDs: %v\n", answerBottom)
}

func top3Ids(nums []int) [3]int {
	// id:count
	counts := make(map[int]int)
	for _, num := range nums {
		counts[num]++
	}

	// Sort IDs by their counts, then by ID for deterministic ties.
	sorted := slices.SortedFunc(maps.Keys(counts), func(a, b int) int {
		return cmp.Or(cmp.Compare(counts[b], counts[a]), cmp.Compare(a, b))
	})

	top3 := [3]int{sorted[0], sorted[1], sorted[2]}

	return top3
}

func bottom3Ids(nums []int) [3]int {
	// id:count
	counts := make(map[int]int)
	for _, num := range nums {
		counts[num]++
	}

	// Sort IDs by their counts in ascending order, then by ID for deterministic ties.
	sorted := slices.SortedFunc(maps.Keys(counts), func(a, b int) int {
		return cmp.Or(cmp.Compare(counts[a], counts[b]), cmp.Compare(a, b))
	})

	bottom3 := [3]int{sorted[0], sorted[1], sorted[2]}
	return bottom3
}

func readTxtToInts(filename string) ([]int, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, err
	}
	lines := strings.Split(string(data), "\n")
	nums := make([]int, 0, len(lines))
	for _, line := range lines {
		if line == "" {
			continue
		}
		num, err := strconv.Atoi(line)
		if err != nil {
			return nil, err
		}
		nums = append(nums, num)
	}
	return nums, nil
}
