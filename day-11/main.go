package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

var testInput = `
acc = acc + 48 if acc < 460
acc = 1538 - acc
acc = 2109 - acc if acc > 1055
acc = acc + 513
acc = acc + -8 if acc > 1554
acc = 3937 - acc
acc = 4773 - acc if acc > 2385
acc = acc + 1 if acc > 2380
acc = 4765 - acc if acc < 2382
acc = acc + -1 if acc < 2384
acc = 4769 - acc if acc < 2385
acc = acc + -359
`

func main() {
	data, err := os.ReadFile("input.txt")
	if err != nil {
		fmt.Println("could not read file")
		panic(err)
	}
	input := strings.TrimSpace(string(data))

	fmt.Println("Part 1: ", part1(input, 2026))
	fmt.Println("Part 2: ", part2(input))
}

func part1(input string, acc int) int {
	lines := strings.SplitSeq(input, "\n")

	for line := range lines {
		line = strings.ReplaceAll(line, "acc", fmt.Sprintf("%d", acc))
		fields := strings.Fields(line)

		if len(fields) == 5 {
			acc = doOperation(acc, fields)
			continue
		}

		if len(fields) == 9 {
			condition := fields[7]
			leftHand := atoi(fields[6])
			rightHand := atoi(fields[8])

			switch condition {
			case "<":
				if leftHand < rightHand {
					acc = doOperation(acc, fields)
				}
			case ">":
				if leftHand > rightHand {
					acc = doOperation(acc, fields)
				}
			}
		}
	}

	return acc
}

func part2(input string) int {
	return 0
}

// ---- Helpers ----

func atoi(s string) int {
	i, _ := strconv.Atoi(s)
	return i
}

func doOperation(acc int, fields []string) int {
	if fields[3] == "-" {
		acc = atoi(fields[2]) - atoi(fields[4])
	} else {
		acc = atoi(fields[2]) + atoi(fields[4])
	}
	return acc
}
