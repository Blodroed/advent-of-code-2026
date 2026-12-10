package main

import (
	"fmt"
	"os"
	"strings"
)

var testInput = `
###################
#@#...#@....#@....#
#.#.#.#.###.#.#####
#...#.#.#.#.#.#...#
#.#####.#.#.#.#.#.#
#....S#...#S#...#S#
###################

#########################
#@..#.#@....#@..#.#@....#
#.###.#.#####.#.#.#####.#
#.....#.#...#.#.#.#.#...#
#####.#.#.###.###.#.#.###
#....S#....S#....S#....S#
#########################

#########################
#@..#...#@....#.#@......#
#.#.#.#.#.#####.#.#.#####
#.#...#.#.#.....#.#.....#
#.#######.#.###.#.#####.#
#...#...#.#...#.#.#...#.#
#.#.#.###.###.#.#.###.#.#
#.#....S#.....#S#...#..S#
#########################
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
	total := 1

	for fieldIndex, field := range getFields(input) {
		fmt.Println("Field:", fieldIndex)
		var robots []Robot
		sum := 0

		for _, subField := range splitToSubFields(field) {
			robotPos, goalPos := findRobotAndGoalPos(subField)
			robots = append(robots, Robot{
				position: robotPos,
				field:    subField,
				goal:     goalPos,
			})
		}

		for robotIndex := range robots {
			robot := &robots[robotIndex]
			robot.findPath()

			for _, path := range robot.paths {
				pathString := convertPathCordsToString(path)
				fmt.Printf(" Robot %d path: %s\n", robotIndex, pathString)
				sum += len(path)
			}
		}
		total *= sum
	}

	return total
}

func part2(input string) int {
	return 0
}

// ---- Helpers ----

type Field [][]rune

// getFields parses the input string into a slice of Field, splitting by double newlines.
func getFields(input string) []Field {
	grids := strings.Split(input, "\n\n")

	fields := make([]Field, 0, len(grids))
	for _, grid := range grids {
		lines := strings.Split(grid, "\n")
		field := make(Field, len(lines))

		for y, line := range lines {
			field[y] = []rune(line)
		}
		fields = append(fields, field)
	}
	return fields
}

/*
splitToSubfields splits a field into smaller subfields

it finds walls (columns of '#', not the edges).
returns a slice of subfields split by the detected walls and removes the '#' edges
*/
func splitToSubFields(field Field) []Field {
	subFields := make([]Field, 0)

	walls := make([]int, 0)

	for x := 1; x < len(field[0])-1; x++ {
		if field[1][x] != '#' {
			continue
		}

		for y := 1; y < len(field)-1; y++ {
			if field[y][x] != '#' {
				break
			}
			if y == len(field)-2 {
				walls = append(walls, x)
			}
		}
	}

	width := len(field[0])
	prev := 1
	for _, wall := range walls {
		subField := make(Field, 0, len(field)-2)
		for y := 1; y < len(field)-1; y++ {
			subField = append(subField, field[y][prev:wall])
		}
		subFields = append(subFields, subField)
		prev = wall + 1
	}
	subField := make(Field, 0, len(field)-2)
	for y := 1; y < len(field)-1; y++ {
		subField = append(subField, field[y][prev:width-1])
	}
	subFields = append(subFields, subField)

	return subFields
}

type Robot struct {
	position Coord
	paths    [][]Direction
	field    Field
	goal     Coord
}

type Coord struct {
	x, y int
}

type Direction struct {
	dx, dy int
}

func (r *Robot) findPath() {
	queue := []Coord{r.position}

	visited := make(map[Coord]bool, len(r.field))
	visited[r.position] = true
	cameFrom := make(map[Coord]Coord, len(r.field))

	directions := []Direction{
		{0, -1}, // up
		{0, 1},  // down
		{-1, 0}, // left
		{1, 0},  // right
	}

	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]

		if current == r.goal {
			path := reconstructPath(cameFrom, r.position, r.goal)
			r.paths = append(r.paths, path)
			return
		}

		for _, direction := range directions {
			next := Coord{
				x: current.x + direction.dx,
				y: current.y + direction.dy,
			}
			if !isValidCoord(r.field, next) || visited[next] {
				continue
			}
			queue = append(queue, next)
			visited[next] = true
			cameFrom[next] = current
		}
	}

}

func findRobotAndGoalPos(field Field) (Coord, Coord) {
	var robotPos, goalPos Coord
	for y, row := range field {
		for x, cell := range row {
			if cell == '@' {
				robotPos = Coord{x, y}
			}
			if cell == 'S' {
				goalPos = Coord{x, y}
			}
		}
	}
	return robotPos, goalPos
}

func isValidCoord(field Field, c Coord) bool {
	if c.y < 0 || c.y >= len(field) {
		return false
	}

	if c.x < 0 || c.x >= len(field[0]) {
		return false
	}

	if field[c.y][c.x] == '#' {
		return false
	}

	return true
}

// reconstructPath backtracks from goal to start and returns moves from start to goal.
func reconstructPath(cameFrom map[Coord]Coord, start, goal Coord) []Direction {
	var path []Direction
	for curr := goal; curr != start; {
		prev := cameFrom[curr]
		path = append(path, Direction{
			dx: curr.x - prev.x,
			dy: curr.y - prev.y,
		})
		curr = prev
	}

	for i, j := 0, len(path)-1; i < j; i, j = i+1, j-1 {
		path[i], path[j] = path[j], path[i]
	}
	return path
}

func convertPathCordsToString(path []Direction) string {
	var result string
	for _, dir := range path {
		switch {
		case dir.dx == 0 && dir.dy == -1:
			result += "U"
		case dir.dx == 0 && dir.dy == 1:
			result += "D"
		case dir.dx == -1 && dir.dy == 0:
			result += "L"
		case dir.dx == 1 && dir.dy == 0:
			result += "R"
		}
	}
	return result
}
