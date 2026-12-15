package main

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"sort"
	"strconv"
	"strings"
)

type Term struct {
	name  string
	coeff float64
}

type Equation struct {
	terms []Term
	rhs   float64
}

func add(m map[string]float64, name string, coeff float64) {
	m[name] += coeff
}

func terms(m map[string]float64) []Term {
	result := make([]Term, 0, len(m))
	for name, coeff := range m {
		if coeff != 0 {
			result = append(result, Term{name, coeff})
		}
	}
	return result
}

// Parse the input into separate X and Y equation systems.
func parse(lines []string) ([]Equation, []Equation, error) {
	var xs, ys []Equation

	for lineNo, line := range lines {
		f := strings.Fields(line)
		if len(f) == 0 {
			continue
		}

		cx := map[string]float64{}
		cy := map[string]float64{}

		switch {
		// A is at 123,456
		case len(f) == 4 && f[1] == "is" && f[2] == "at":
			xy := strings.Split(f[3], ",")
			if len(xy) != 2 {
				return nil, nil, fmt.Errorf("line %d: invalid coordinate", lineNo+1)
			}

			x, err := strconv.ParseFloat(xy[0], 64)
			if err != nil {
				return nil, nil, err
			}

			y, err := strconv.ParseFloat(xy[1], 64)
			if err != nil {
				return nil, nil, err
			}

			add(cx, f[0], 1)
			add(cy, f[0], 1)

			xs = append(xs, Equation{terms(cx), x})
			ys = append(ys, Equation{terms(cy), y})

		// B is +17,-161 from A
		case len(f) == 5 && f[1] == "is" && f[3] == "from":
			offset := strings.Split(f[2], ",")
			if len(offset) != 2 {
				return nil, nil, fmt.Errorf("line %d: invalid offset", lineNo+1)
			}

			dx, err := strconv.ParseFloat(offset[0], 64)
			if err != nil {
				return nil, nil, err
			}

			dy, err := strconv.ParseFloat(offset[1], 64)
			if err != nil {
				return nil, nil, err
			}

			// B - A = offset
			add(cx, f[0], 1)
			add(cx, f[4], -1)

			add(cy, f[0], 1)
			add(cy, f[4], -1)

			xs = append(xs, Equation{terms(cx), dx})
			ys = append(ys, Equation{terms(cy), dy})

		// C is between A and B
		case len(f) == 6 && f[1] == "is" && f[2] == "between":
			// 2C - A - B = 0
			add(cx, f[0], 2)
			add(cx, f[3], -1)
			add(cx, f[5], -1)

			add(cy, f[0], 2)
			add(cy, f[3], -1)
			add(cy, f[5], -1)

			xs = append(xs, Equation{terms(cx), 0})
			ys = append(ys, Equation{terms(cy), 0})

		default:
			return nil, nil, fmt.Errorf(
				"line %d: unknown instruction: %s",
				lineNo+1, line,
			)
		}
	}

	return xs, ys, nil
}

// Solve for one target variable using Gauss-Jordan elimination.
func solve(eqs []Equation, target string) (float64, error) {
	// Build variable -> equations lookup.
	varToEq := map[string][]int{}

	for i, eq := range eqs {
		for _, t := range eq.terms {
			varToEq[t.name] = append(varToEq[t.name], i)
		}
	}

	if _, ok := varToEq[target]; !ok {
		return 0, fmt.Errorf("target %s not found", target)
	}

	// Only solve the connected component containing the target.
	// Other disconnected variables cannot affect its answer.
	seenVars := map[string]bool{target: true}
	seenEqs := map[int]bool{}

	queue := []string{target}

	for len(queue) > 0 {
		v := queue[0]
		queue = queue[1:]

		for _, ei := range varToEq[v] {
			if seenEqs[ei] {
				continue
			}

			seenEqs[ei] = true

			for _, t := range eqs[ei].terms {
				if !seenVars[t.name] {
					seenVars[t.name] = true
					queue = append(queue, t.name)
				}
			}
		}
	}

	// Assign each variable a matrix column.
	names := make([]string, 0, len(seenVars))
	for name := range seenVars {
		names = append(names, name)
	}
	sort.Strings(names)

	// Put the target in column zero.
	for i, name := range names {
		if name == target {
			names[0], names[i] = names[i], names[0]
			break
		}
	}

	index := map[string]int{}
	for i, name := range names {
		index[name] = i
	}

	// Build the augmented matrix.
	// Each row represents:
	// a1*x1 + a2*x2 + ... + an*xn = rhs
	eqIDs := make([]int, 0, len(seenEqs))
	for ei := range seenEqs {
		eqIDs = append(eqIDs, ei)
	}
	sort.Ints(eqIDs)

	m := len(eqIDs)
	n := len(names)

	matrix := make([][]float64, m)

	for r, ei := range eqIDs {
		matrix[r] = make([]float64, n+1)

		for _, t := range eqs[ei].terms {
			matrix[r][index[t.name]] += t.coeff
		}

		matrix[r][n] = eqs[ei].rhs
	}

	// Gauss-Jordan elimination.
	const eps = 1e-9

	pivots := []int{}
	pivotRow := 0

	for col := 0; col < n && pivotRow < m; col++ {
		// Find the best pivot row.
		best := pivotRow

		for r := pivotRow + 1; r < m; r++ {
			if math.Abs(matrix[r][col]) >
				math.Abs(matrix[best][col]) {
				best = r
			}
		}

		if math.Abs(matrix[best][col]) < eps {
			continue
		}

		// Swap pivot row into position.
		matrix[pivotRow], matrix[best] =
			matrix[best], matrix[pivotRow]

		// Normalize pivot row.
		pivot := matrix[pivotRow][col]

		for c := col; c <= n; c++ {
			matrix[pivotRow][c] /= pivot
		}

		// Eliminate this column from every other row.
		for r := 0; r < m; r++ {
			if r == pivotRow {
				continue
			}

			factor := matrix[r][col]

			if math.Abs(factor) < eps {
				continue
			}

			for c := col; c <= n; c++ {
				matrix[r][c] -= factor * matrix[pivotRow][c]
			}
		}

		pivots = append(pivots, col)
		pivotRow++
	}

	// Check for inconsistent equations.
	for r := pivotRow; r < m; r++ {
		if math.Abs(matrix[r][n]) > 1e-6 {
			return 0, fmt.Errorf("inconsistent equations")
		}
	}

	// Find the target's pivot row.
	targetRow := -1

	for r, col := range pivots {
		if col == 0 {
			targetRow = r
			break
		}
	}

	if targetRow == -1 {
		return 0, fmt.Errorf("%s is not uniquely determined", target)
	}

	// Check whether the target depends on any free variables.
	isPivot := make([]bool, n)

	for _, col := range pivots {
		isPivot[col] = true
	}

	for col := 0; col < n; col++ {
		if !isPivot[col] &&
			math.Abs(matrix[targetRow][col]) > 1e-7 {
			return 0, fmt.Errorf(
				"%s depends on free variable %s",
				target, names[col],
			)
		}
	}

	return matrix[targetRow][n], nil
}

func part1(xs, ys []Equation) [2]int {
	target := "SHOVEL"

	x, err := solve(xs, target)
	if err != nil {
		panic(err)
	}

	y, err := solve(ys, target)
	if err != nil {
		panic(err)
	}

	return [2]int{int(x), int(y)}
}

func part2(xs, ys []Equation) [2]int {
	target := "X"

	x, err := solve(xs, target)
	if err != nil {
		panic(err)
	}

	y, err := solve(ys, target)

	if err != nil {
		panic(err)
	}

	return [2]int{int(x), int(y)}
}

func main() {
	file, err := os.Open("input.txt")

	if err != nil {
		panic(err)
	}

	scanner := bufio.NewScanner(file)

	var lines []string

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())

		if line != "" {
			lines = append(lines, line)
		}
	}

	if err := scanner.Err(); err != nil {
		panic(err)
	}

	xs, ys, err := parse(lines)
	if err != nil {
		panic(err)
	}

	res := part1(xs, ys)
	fmt.Printf("The result for part one is: (%d, %d).\n", res[0], res[1])
	res = part2(xs, ys)
	fmt.Printf("The result for part two is: (%d, %d).\n", res[0], res[1])
}
