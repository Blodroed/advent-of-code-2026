package main

import (
	"os"
	"strings"
)

var colors = []rune{'r', 'o', 'y', 'g', 'b', 'v'}

/*
var testInput = []string{
	"rgbrgbrgbr",
	"?rv",
	"o??v???y",
	"??bg?v??",
	"??b?????",
	"???",
}
*/

func main() {
	data, err := os.ReadFile("input.txt")
	if err != nil {
		panic(err)
	}

	lines := strings.Split(strings.TrimSpace(string(data)), "\n")
	result := shortestSequences(lines)

	sum := 0
	for _, r := range result {
		sum += len(r)
	}
	println("Part 1 solution:", sum)

	// Part 2
	barcode := strings.ReplaceAll(string(data), "\n", "")

	count := make(map[rune]int)
	for _, c := range barcode {
		count[c]++
	}

	sequence := magicShortestSequence(barcode, count)
	println("Part 2 sequence:", sequence)
	println("Part 2 solution:", len(sequence))

}

func shortestSequences(input []string) []string {
	result := make([]string, len(input))

inputLoop:
	for i, s := range input {
		count := make(map[rune]int)

		for _, c := range s {
			count[c]++
		}

		knownColors := len(count)
		if _, ok := count['?']; ok {
			knownColors--
		}

		// pick the first color if all are wildcards ('?')
		if knownColors == 0 {
			result[i] = string(colors[0])
			continue inputLoop
		}

		// pick the color if there is only one known color in the sequence
		if knownColors == 1 {
			for c := range count {
				if c != '?' {
					result[i] = string(c)
					break
				}
			}
			continue inputLoop
		}

		// If there are no wildcards ('?'), can shortcut directly to finding the shortest repeating sequence
		if _, ok := count['?']; !ok {
			target := []rune(s)
			for k := 1; k <= len(target); k++ {
				matches := true
				for pos := k; pos < len(target); pos++ {
					if target[pos] != target[pos%k] {
						matches = false
						break
					}
				}
				if matches {
					result[i] = string(target[:k])
					break
				}
			}
			continue inputLoop
		}

		// Since there are wildcards and multiple colors, we need to do some magic
		result[i] = magicShortestSequence(s, count)
		continue inputLoop
	}

	return result
}

func magicShortestSequence(sequence string, count map[rune]int) string {
	// reduce the color set to only the colors present in the sequence (excluding '?')
	keys := make([]rune, 0, len(count))
	for c := range count {
		if c != '?' {
			keys = append(keys, c)
		}
	}

	target := []rune(sequence)

	for k := 1; k <= len(target); k++ {
		pattern := make([]rune, k)
		assigned := make([]bool, k)
		valid := true

		for i, c := range target {
			if c == '?' {
				continue
			}

			slot := i % k

			if assigned[slot] && pattern[slot] != c {
				valid = false
				break
			}

			pattern[slot] = c
			assigned[slot] = true
		}

		if !valid {
			continue
		}

		for slot := range pattern {
			if !assigned[slot] {
				if len(keys) > 0 {
					pattern[slot] = keys[0]
				} else {
					pattern[slot] = colors[0]
				}
			}
		}

		return string(pattern)
	}

	return ""
}
