package main

import (
	"fmt"
	"os"
	"strings"
)

/*
# is an obstruction; no traces can pass through this tile.
. is a damaged trace. A trace clearly was supposed to be here, but you can't tell what shape it needs to be.
| is a vertical trace. It connects to the tiles above and below it.
- is a horizontal trace. It connects to its left and right.
The last four types of tiles are all corner-shaped traces:
	F connects to the tile below it and the tile to the right.
	7 connects to the tile below it and the tile to the left.
	L connects to the tile above it and the tile to the right.
	J connects to the tile above it and the tile to the left.
*/

var testInput = `
...#..
......
F...F.
L..7..
......
...#..
`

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
	var mainboard [][]rune
	lines := strings.SplitSeq(strings.TrimSpace(input), "\n")
	for line := range lines {
		mainboard = append(mainboard, []rune(line))
	}

	for {
		updated := false
		for x, row := range mainboard {
			for y, cell := range row {
				if cell != '.' {
					continue
				}

				var left, right, up, down rune
				if y-1 < 0 {
					left = '#'
				} else {
					left = mainboard[x][y-1]
				}
				if y+1 >= len(row) {
					right = '#'
				} else {
					right = mainboard[x][y+1]
				}
				if x-1 < 0 {
					up = '#'
				} else {
					up = mainboard[x-1][y]
				}
				if x+1 >= len(mainboard) {
					down = '#'
				} else {
					down = mainboard[x+1][y]
				}

				// infer the corner of the cell based on its neighbors
				trace, ok := findTrace(cell, left, right, up, down)
				if ok {
					updated = true
					mainboard[x][y] = trace
					continue
				}

			}
		}

		if !updated {
			break
		}
	}

	fmt.Println("Final board:")
	for _, row := range mainboard {
		fmt.Println(string(row))
	}
	return uSecondsToPrint(mainboard)
}

func part2(input string) int {
	return 0
}

// ---- Helpers ----

const (
	north = 1 << iota
	east
	south
	west
)

func connectionMask(pipe rune) int {
	switch pipe {
	case '|':
		return north | south
	case '-':
		return east | west
	case 'F':
		return east | south
	case '7':
		return south | west
	case 'L':
		return north | east
	case 'J':
		return north | west
	default:
		return 0
	}
}

var possibleTraces = []rune{'|', '-', 'F', '7', 'L', 'J'}

// findTrace attempts to infer the correct trace for a damaged cell based on its neighbors.
// It returns the inferred trace and true if a unique trace can be determined, otherwise returns false.
func findTrace(cell, left, right, up, down rune) (rune, bool) {
	if cell != '.' {
		return cell, false
	}

	neighbors := [...]struct {
		tile                   rune
		cellSide, neighborSide int
	}{
		{left, west, east},
		{right, east, west},
		{up, north, south},
		{down, south, north},
	}

	var inferred rune

	for _, trace := range possibleTraces {
		mask := connectionMask(trace)
		matches := true

		for _, neighbor := range neighbors {
			if neighbor.tile == '.' {
				continue
			}

			cellConnects := mask&neighbor.cellSide != 0
			neighborConnects := connectionMask(neighbor.tile)&neighbor.neighborSide != 0

			if cellConnects != neighborConnects {
				matches = false
				break
			}
		}

		if !matches {
			continue
		}
		if inferred != 0 {
			return cell, false // More than one shape fits.
		}
		inferred = trace
	}

	if inferred == 0 {
		return cell, false
	}
	return inferred, true
}

// uSecondsToPrint sums up the microseconds required to print all new traces.
func uSecondsToPrint(newTraces [][]rune) int {
	sum := 0

	for i, row := range newTraces {
		for j, cell := range row {
			factor := 1 + i + j*1000
			switch cell {
			case '|':
				sum += 2 * factor
			case '-':
				sum += 3 * factor
			case 'F':
				sum += 5 * factor
			case '7':
				sum += 7 * factor
			case 'L':
				sum += 11 * factor
			case 'J':
				sum += 13 * factor
			}
		}
	}

	return sum
}
