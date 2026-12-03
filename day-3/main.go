package main

import (
	"fmt"
	"os"
	"strings"
)

func importInput() []string {
	data, err := os.ReadFile("input.txt")
	if err != nil {
		panic(err)
	}
	return strings.Split(strings.TrimSpace(string(data)), "\n")
}

func main() {
	input := importInput()
	count := countSquares(input)
	rotationCount := countRotationSquares(input)
	totalCount := count + rotationCount
	fmt.Printf("The input contained %d squares\n", count)
	fmt.Printf("The input contained %d rotation squares\n", rotationCount)
	fmt.Printf("The total number of squares is %d\n", totalCount)

}

func countSquares(square []string) int {
	squares := 0

	for i, line := range square {
		if i+1 == len(square) {
			// there are no possible squares on the last line
			break
		}

		for j, c := range line {
			if c != '#' {
				continue
			}

			for x := 1; i+x < len(square) && j+x < len(line); x++ {
				bottom := square[i+x]
				if j+x >= len(bottom) {
					continue
				}

				if line[j+x] == '#' &&
					bottom[j] == '#' &&
					bottom[j+x] == '#' {
					squares++
				}
			}
		}
	}

	return squares
}

func countRotationSquares(square []string) int {
	count := 0

	for i, line := range square {
		for j, c := range line {
			if j-1 < 0 || j+1 >= len(line) {
				// skip lines that are too close to the edge to form a square
				continue
			}

			if c != '#' {
				continue
			}

			for x := 1; i+x < len(square) && j+x < len(line); x++ {
				for shift := 1; j-shift >= 0 && j+x < len(line); shift++ {
					if i+x+shift >= len(square) {
						break
					}

					leftCorner := square[i+x][j-shift]
					rightCorner := square[i+shift][j+x]
					bottomCorner := square[i+x+shift][j+x-shift]

					if leftCorner == '#' && rightCorner == '#' && bottomCorner == '#' {
						count++
					}
				}
			}
		}
	}

	return count
}
