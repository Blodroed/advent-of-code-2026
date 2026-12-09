package main

import (
	"fmt"
	"math/big"
	"os"
	"sort"
	"strconv"
	"strings"
)

/*var testInput = `
AXX is at 10606,13707
BXXX is +17,-161 from AXX
C is -91,+60 from DXXXX
EX is at 10379,13888
G is +0,-0 from H
SHOVEL is between FX and C
FX is at 9960,13817
DXXXX is between EX and BXXX
`*/

func main() {
	data, err := os.ReadFile("input.txt")
	if err != nil {
		fmt.Println("could not read file")
		panic(err)
	}
	input := strings.TrimSpace(string(data))

	//testInput := strings.TrimSpace(testInput)

	fmt.Println("Part 1: ", part1(input))
	fmt.Println("Part 2: ", part2(input))
}

func part1(input string) string {
	return solve(input, "SHOVEL")
}

func part2(input string) string {
	return solve(input, "X")
}

func solve(input, target string) string {
	equations, err := parseEquations(input)
	if err != nil {
		panic(err)
	}

	result, err := solveTarget(equations, target)
	if err != nil {
		panic(err)
	}
	return result
}

// ---- Helpers ----

type Location struct {
	x int
	y int
}

type ReverseFrom struct {
	id     string
	offset Location
}

type ReverseBetween struct {
	id      string
	otherID string
}

type Equation struct {
	coefficients map[string]int
	result       Location
}

func parseEquation(line string) (Equation, error) {
	id, instruction, ok := strings.Cut(line, " ")
	if !ok {
		return Equation{}, fmt.Errorf("invalid line: %q", line)
	}

	if coords, ok := strings.CutPrefix(instruction, "is at "); ok {
		xStr, yStr, _ := strings.Cut(coords, ",")

		x, _ := strconv.Atoi(xStr)
		y, _ := strconv.Atoi(yStr)

		return Equation{
			coefficients: map[string]int{id: 1},
			result:       Location{x: x, y: y},
		}, nil
	}

	if offset, refId, ok := strings.Cut(instruction, " from "); ok {
		offset, _ = strings.CutPrefix(offset, "is ")
		xStr, yStr, _ := strings.Cut(offset, ",")

		x, _ := strconv.Atoi(xStr)
		y, _ := strconv.Atoi(yStr)

		coefficients := make(map[string]int)
		coefficients[id]++
		coefficients[refId]--

		return Equation{
			coefficients: coefficients,
			result:       Location{x: x, y: y},
		}, nil
	}

	if refs, ok := strings.CutPrefix(instruction, "is between "); ok {
		firstID, secondID, _ := strings.Cut(refs, " and ")

		coefficients := make(map[string]int)
		coefficients[id] += 2
		coefficients[firstID]--
		coefficients[secondID]--

		return Equation{
			coefficients: coefficients,
			result:       Location{x: 0, y: 0},
		}, nil
	}

	return Equation{}, fmt.Errorf("unsupported instruction: %q", instruction)
}

func parseEquations(input string) ([]Equation, error) {
	lines := strings.Split(strings.TrimSpace(input), "\n")
	equations := make([]Equation, 0, len(lines))

	for _, line := range lines {
		equation, err := parseEquation(line)
		if err != nil {
			return nil, err
		}
		equations = append(equations, equation)
	}

	return equations, nil
}

func buildMatrix(equations []Equation, target string) ([][]*big.Rat, []string) {
	ids := make(map[string]bool)
	for _, equation := range equations {
		for id := range equation.coefficients {
			ids[id] = true
		}
	}

	// Put the target last so elimination can isolate it.
	delete(ids, target)
	columns := make([]string, 0, len(ids)+1)
	for id := range ids {
		columns = append(columns, id)
	}
	sort.Strings(columns)
	columns = append(columns, target)

	columnIndex := make(map[string]int)
	for i, id := range columns {
		columnIndex[id] = i
	}

	matrix := make([][]*big.Rat, len(equations))
	for row, equation := range equations {
		matrix[row] = make([]*big.Rat, len(columns)+2)
		for col := range matrix[row] {
			matrix[row][col] = new(big.Rat)
		}

		for id, coefficient := range equation.coefficients {
			matrix[row][columnIndex[id]].SetInt64(int64(coefficient))
		}
		matrix[row][len(columns)].SetInt64(int64(equation.result.x))
		matrix[row][len(columns)+1].SetInt64(int64(equation.result.y))
	}

	return matrix, columns
}

func eliminate(matrix [][]*big.Rat, variableCount int) {
	pivotRow := 0

	for col := 0; col < variableCount && pivotRow < len(matrix); col++ {
		// Find a row that can eliminate this column.
		selected := pivotRow
		for selected < len(matrix) && matrix[selected][col].Sign() == 0 {
			selected++
		}
		if selected == len(matrix) {
			continue
		}

		matrix[pivotRow], matrix[selected] = matrix[selected], matrix[pivotRow]

		// Make the pivot equal to 1.
		pivot := new(big.Rat).Set(matrix[pivotRow][col])
		for j := col; j < len(matrix[pivotRow]); j++ {
			matrix[pivotRow][j].Quo(matrix[pivotRow][j], pivot)
		}

		// Remove this variable from all rows below the pivot.
		for row := pivotRow + 1; row < len(matrix); row++ {
			factor := new(big.Rat).Set(matrix[row][col])
			if factor.Sign() == 0 {
				continue
			}

			for j := col; j < len(matrix[row]); j++ {
				product := new(big.Rat).Mul(factor, matrix[pivotRow][j])
				matrix[row][j].Sub(matrix[row][j], product)
			}
		}

		pivotRow++
	}
}

func solveTarget(equations []Equation, target string) (string, error) {
	matrix, columns := buildMatrix(equations, target)
	eliminate(matrix, len(columns))

	targetCol := len(columns) - 1
	var targetRow []*big.Rat

	for _, row := range matrix {
		otherVariables := false
		for col := range targetCol {
			if row[col].Sign() != 0 {
				otherVariables = true
				break
			}
		}

		if otherVariables {
			continue
		}

		if row[targetCol].Sign() != 0 {
			targetRow = row
		} else if row[len(columns)].Sign() != 0 || row[len(columns)+1].Sign() != 0 {
			return "", fmt.Errorf("inconsistent equations")
		}
	}

	if targetRow == nil {
		return "", fmt.Errorf("cannot determine location for %s", target)
	}

	x := new(big.Rat).Quo(targetRow[len(columns)], targetRow[targetCol])
	y := new(big.Rat).Quo(targetRow[len(columns)+1], targetRow[targetCol])
	if !x.IsInt() || !y.IsInt() {
		return "", fmt.Errorf("non-integer location for %s: %s,%s", target, x, y)
	}

	return fmt.Sprintf("%s,%s", x.Num(), y.Num()), nil
}
