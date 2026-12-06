package main

import (
	"fmt"
	"math"
	"os"
	"slices"
	"strconv"
	"strings"
)

/*
	The nodes are untangled into an orthogonal grid.
	This means that they can only have at most 4 edges.

	Step 1: Store the nodes with a reference to the nodes it is connected to
	Step 2: find a corner
	Step 3: put corner into (0,0)
	Step 4: put that corners ref into (1,0) and (0,1)
	Step 5: remove refs from corner, and corner from refs
	Step 6: put node that (1,0) and (0,1) references into (1,1)
	Step 7: put (1,0) last ref into (2,0), (0,1) last ref into (0,2)
	Step 8: loop this with (x,y), (i,j) until the grid is complete

	Part 2:

	id:1 goes to 47,30
	id:2 goes to 29,59
	id:3 goes to 56,35

	Step 1: temp find (x,y) of 1,2,3,2026
	Step 2: find vector that would move 1 to 47,30 and store that value
	Step 3: factor both 2, 3 by that value vector1
	Step 4:
*/

var testInput = `
7-8
6-9,8
1-4,6
5-7,6,2
9-2,4
3-1
8-3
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
	grid := buildGrid(parseNodes(input))

	size := len(grid)
	middleVal, _ := strconv.Atoi(grid[size/2][size/2])
	return middleVal
}

func part2(input string) string {
	grid := buildGrid(parseNodes(input))

	type vec struct{ x, y int }

	var orientations = []func(vec) vec{
		func(v vec) vec { return vec{v.x, v.y} },
		func(v vec) vec { return vec{-v.y, v.x} },
		func(v vec) vec { return vec{-v.x, -v.y} },
		func(v vec) vec { return vec{v.y, -v.x} },
		func(v vec) vec { return vec{-v.x, v.y} },
		func(v vec) vec { return vec{v.x, -v.y} },
		func(v vec) vec { return vec{v.y, v.x} },
		func(v vec) vec { return vec{-v.y, -v.x} },
	}

	// Step 1: find (x,y) of 1, 2, 3 and 2026 in our grid
	var p1, p2, p3, p2026 vec
	for y, row := range grid {
		for x, id := range row {
			switch id {
			case "1":
				p1 = vec{x, y}
			case "2":
				p2 = vec{x, y}
			case "3":
				p3 = vec{x, y}
			case "2026":
				p2026 = vec{x, y}
			}
		}
	}

	// where 1, 2 and 3 have to end up
	q1, q2, q3 := vec{47, 30}, vec{29, 59}, vec{56, 35}

	sub := func(a, b vec) vec { return vec{a.x - b.x, a.y - b.y} }

	for _, f := range orientations {
		if f(sub(p2, p1)) == sub(q2, q1) && f(sub(p3, p1)) == sub(q3, q1) {
			shift := sub(q1, f(p1))
			target := f(p2026)
			return fmt.Sprintf("%d,%d", target.x+shift.x, target.y+shift.y)
		}
	}

	return "no orientation matched"
}


// ---- Helpers ----

// parseNodes builds the node map: each id with the ids it is connected to
func parseNodes(input string) map[string][]string {
	lines := strings.Split(input, "\n")

	nodes := make(map[string][]string, 0)

	// build node map
	for _, line := range lines {
		id, refStr, _ := strings.Cut(line, "-")

		ref := strings.SplitSeq(refStr, ",")

		for idRef := range ref {
			if !slices.Contains(nodes[id], idRef) {
				nodes[id] = append(nodes[id], idRef)
			}

			if !slices.Contains(nodes[idRef], id) {
				nodes[idRef] = append(nodes[idRef], id)
			}
		}
	}

	return nodes
}

// buildGrid untangles the node map into a square grid, indexed grid[y][x].
// It removes refs from nodes while it works, so nodes is empty afterwards.
func buildGrid(nodes map[string][]string) [][]string {
	// prepare the grid
	size := int(math.Sqrt(float64(len(nodes))))
	grid := make([][]string, size)
	for i := range grid {
		grid[i] = make([]string, size)
	}

	// find a corner (only 2 refs)
	corner := ""
	for id, refs := range nodes {
		if len(refs) == 2 {
			corner = id
			break
		}
	}

	// corner into (0,0), its refs into (1,0) and (0,1)
	place(nodes, grid, 0, 0, corner)
	cornerRefs := slices.Clone(nodes[corner])
	place(nodes, grid, 1, 0, cornerRefs[0])
	place(nodes, grid, 0, 1, cornerRefs[1])

	// walk the anti-diagonals (x+y == d)
	for d := 2; d <= 2*(size-1); d++ {
		// interior cells are the shared ref of the left and up neighbours
		for x := max(1, d-size+1); x <= min(d-1, size-1); x++ {
			y := d - x
			left, up := grid[y][x-1], grid[y-1][x]
			for _, r := range nodes[left] {
				if slices.Contains(nodes[up], r) {
					place(nodes, grid, x, y, r)
					break
				}
			}
		}

		// edge cells are the last remaining ref of the previous edge cell
		if d < size {
			place(nodes, grid, d, 0, nodes[grid[0][d-1]][0])
			place(nodes, grid, 0, d, nodes[grid[d-1][0]][0])
		}
	}

	return grid
}

// unlink removes a from b's refs and b from a's refs (Step 5)
func unlink(nodes map[string][]string, a, b string) {
	nodes[a] = slices.DeleteFunc(nodes[a], func(r string) bool { return r == b })
	nodes[b] = slices.DeleteFunc(nodes[b], func(r string) bool { return r == a })
}

// place puts a node at (x,y) and cuts its edges to the already placed left/up neighbours
func place(nodes map[string][]string, grid [][]string, x, y int, id string) {
	grid[y][x] = id
	if x > 0 {
		unlink(nodes, id, grid[y][x-1])
	}
	if y > 0 {
		unlink(nodes, id, grid[y-1][x])
	}
}