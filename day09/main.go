package main

import (
	"bufio"
	"fmt"
	"os"
)

var costs = map[byte]int{
	'|': 2,
	'-': 3,
	'F': 5,
	'7': 7,
	'L': 11,
	'J': 13,
}

const (
	UP = iota
	RIGHT
	DOWN
	LEFT
)

var shapeLinks = [6]uint8{
	0b0101, // | UP + DOWN
	0b1010, // - RIGHT + LEFT
	0b0110, // F RIGHT + DOWN
	0b1100, // 7 DOWN + LEFT
	0b0011, // L UP + RIGHT
	0b1001, // J UP + LEFT
}

var shapeChars = [6]byte{'|', '-', 'F', '7', 'L', 'J'}

var opposite = [4]int{
	DOWN, LEFT, UP, RIGHT,
}

var dr = [4]int{-1, 0, 1, 0}
var dc = [4]int{0, 1, 0, -1}

const allShapes uint8 = 0b111111

func parseInput() [][]byte {
	file, err := os.Open("input.txt")
	if err != nil {
		panic(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	grid := [][]byte{}

	for scanner.Scan() {
		line := scanner.Bytes()
		grid = append(grid, append([]byte(nil), line...))
	}

	if err := scanner.Err(); err != nil {
		panic(err)
	}

	return grid
}

func printGrid(grid [][]byte) {
	for _, row := range grid {
		fmt.Println(string(row))
	}
}

// ------------------------------------
// Part 1
// ------------------------------------

func part1(grid [][]byte) int {
	changes := 1

	for changes > 0 {
		changes = 0

		for i, row := range grid {
			for j, c := range row {
				if c != '.' {
					continue
				}

				goodDirs := map[string]bool{}
				anyDirs := map[string]bool{}

				for key, val := range map[string][]int{
					"down":  {1, 0},
					"up":    {-1, 0},
					"right": {0, 1},
					"left":  {0, -1},
				} {
					k, l := i+val[0], j+val[1]

					if k < 0 || k >= len(grid) ||
						l < 0 || l >= len(row) {
						continue
					}

					switch key {
					case "down":
						switch grid[k][l] {
						case '|', 'L', 'J':
							goodDirs[key] = true
						case '.':
							anyDirs[key] = true
						}

					case "up":
						switch grid[k][l] {
						case '|', 'F', '7':
							goodDirs[key] = true
						case '.':
							anyDirs[key] = true
						}

					case "right":
						switch grid[k][l] {
						case '-', '7', 'J':
							goodDirs[key] = true
						case '.':
							anyDirs[key] = true
						}

					case "left":
						switch grid[k][l] {
						case '-', 'L', 'F':
							goodDirs[key] = true
						case '.':
							anyDirs[key] = true
						}
					}
				}

				newDirs := map[string]bool{}

				if len(goodDirs) == 2 {
					newDirs = goodDirs
				} else if len(goodDirs) == 1 && len(anyDirs) == 1 {
					for k := range goodDirs {
						newDirs[k] = true
					}
					for k := range anyDirs {
						newDirs[k] = true
					}
				} else if len(goodDirs) == 0 && len(anyDirs) == 2 {
					newDirs = anyDirs
				} else {
					continue
				}

				switch {
				case newDirs["up"] && newDirs["down"]:
					grid[i][j] = '|'

				case newDirs["left"] && newDirs["right"]:
					grid[i][j] = '-'

				case newDirs["down"] && newDirs["right"]:
					grid[i][j] = 'F'

				case newDirs["left"] && newDirs["down"]:
					grid[i][j] = '7'

				case newDirs["up"] && newDirs["right"]:
					grid[i][j] = 'L'

				case newDirs["up"] && newDirs["left"]:
					grid[i][j] = 'J'

				default:
					continue
				}

				changes++
			}
		}
	}

	sum := 0

	for i, row := range grid {
		for j, c := range row {
			if c == '.' || c == '#' {
				continue
			}

			sum += costs[c] * (1 + i + j*1000)
		}
	}

	return sum
}

// ------------------------------------
// Part 2: Candidate representation
// ------------------------------------

func bitCount(x uint8) int {
	count := 0

	for x != 0 {
		count++
		x &= x - 1
	}

	return count
}

func candidatesFor(c byte) uint8 {
	if c == '.' {
		return allShapes
	}

	for i, shape := range shapeChars {
		if c == shape {
			return 1 << i
		}
	}

	return 0
}

func hasConnection(shape, dir int) bool {
	return shapeLinks[shape]&(1<<dir) != 0
}

// ------------------------------------
// Part 2: Constraint propagation
// ------------------------------------

func propagate(
	grid [][]byte,
	candidates []uint8,
) bool {
	rows := len(grid)
	cols := len(grid[0])

	changed := true

	for changed {
		changed = false

		for r := 0; r < rows; r++ {
			for c := 0; c < cols; c++ {
				id := r*cols + c

				if grid[r][c] == '#' {
					continue
				}

				current := candidates[id]
				filtered := current

				for shape := 0; shape < 6; shape++ {
					bit := uint8(1 << shape)

					if current&bit == 0 {
						continue
					}

					valid := true

					for d := 0; d < 4; d++ {
						nr := r + dr[d]
						nc := c + dc[d]

						connects := hasConnection(shape, d)

						// Board boundary.
						if nr < 0 || nr >= rows ||
							nc < 0 || nc >= cols {

							if connects {
								valid = false
								break
							}

							continue
						}

						// Obstruction.
						if grid[nr][nc] == '#' {
							if connects {
								valid = false
								break
							}

							continue
						}

						neighbor := candidates[nr*cols+nc]

						compatible := false

						for ns := 0; ns < 6; ns++ {
							if neighbor&(1<<ns) == 0 {
								continue
							}

							otherConnects := hasConnection(
								ns,
								opposite[d],
							)

							if connects == otherConnects {
								compatible = true
								break
							}
						}

						if !compatible {
							valid = false
							break
						}
					}

					if !valid {
						filtered &^= bit
					}
				}

				if filtered == 0 {
					return false
				}

				if filtered != current {
					candidates[id] = filtered
					changed = true
				}
			}
		}
	}

	return true
}

// ------------------------------------
// Part 2: Union-Find
// ------------------------------------

type DSU struct {
	parent []int
	size   []int
}

func newDSU(n int) *DSU {
	d := &DSU{
		parent: make([]int, n),
		size:   make([]int, n),
	}

	for i := 0; i < n; i++ {
		d.parent[i] = i
		d.size[i] = 1
	}

	return d
}

func (d *DSU) find(x int) int {
	if d.parent[x] != x {
		d.parent[x] = d.find(d.parent[x])
	}

	return d.parent[x]
}

func (d *DSU) union(a, b int) bool {
	a = d.find(a)
	b = d.find(b)

	if a == b {
		return false
	}

	if d.size[a] < d.size[b] {
		a, b = b, a
	}

	d.parent[b] = a
	d.size[a] += d.size[b]

	return true
}

// Returns true if a forced cycle excludes some cells.
func hasPrematureLoop(
	grid [][]byte,
	candidates []uint8,
) bool {
	rows := len(grid)
	cols := len(grid[0])

	total := 0

	for r := 0; r < rows; r++ {
		for c := 0; c < cols; c++ {
			if grid[r][c] != '#' {
				total++
			}
		}
	}

	dsu := newDSU(rows * cols)

	for r := 0; r < rows; r++ {
		for c := 0; c < cols; c++ {
			if grid[r][c] == '#' {
				continue
			}

			id := r*cols + c
			mask := candidates[id]

			// Only RIGHT and DOWN to avoid duplicate edges.
			for _, dir := range []int{RIGHT, DOWN} {
				nr := r + dr[dir]
				nc := c + dc[dir]

				if nr >= rows || nc >= cols {
					continue
				}

				if grid[nr][nc] == '#' {
					continue
				}

				// Check whether every candidate connects here.
				forced := true

				for s := 0; s < 6; s++ {
					if mask&(1<<s) != 0 &&
						!hasConnection(s, dir) {

						forced = false
						break
					}
				}

				if !forced {
					continue
				}

				neighborID := nr*cols + nc
				neighborMask := candidates[neighborID]

				// The other cell must also be forced to connect.
				forcedBack := true

				for s := 0; s < 6; s++ {
					if neighborMask&(1<<s) != 0 &&
						!hasConnection(s, opposite[dir]) {

						forcedBack = false
						break
					}
				}

				if !forcedBack {
					continue
				}

				if !dsu.union(id, neighborID) {
					root := dsu.find(id)

					if dsu.size[root] < total {
						return true
					}
				}
			}
		}
	}

	return false
}

// ------------------------------------
// Part 2: Backtracking
// ------------------------------------

func search(
	grid [][]byte,
	candidates []uint8,
) bool {
	// Propagate all local constraints.
	if !propagate(grid, candidates) {
		return false
	}

	// Reject premature cycles.
	if hasPrematureLoop(grid, candidates) {
		return false
	}

	// Find the cell with the fewest remaining candidates.
	bestID := -1
	bestCount := 7

	for id, mask := range candidates {
		count := bitCount(mask)

		if count > 1 && count < bestCount {
			bestID = id
			bestCount = count
		}
	}

	// All cells are determined.
	if bestID == -1 {
		return true
	}

	// Try each possible shape.
	for s := 0; s < 6; s++ {
		bit := uint8(1 << s)

		if candidates[bestID]&bit == 0 {
			continue
		}

		// Copy state for backtracking.
		next := append([]uint8(nil), candidates...)

		next[bestID] = bit

		if search(grid, next) {
			copy(candidates, next)
			return true
		}
	}

	return false
}

// ------------------------------------
// Part 2
// ------------------------------------

func part2(grid [][]byte) int {
	rows := len(grid)
	cols := len(grid[0])

	candidates := make([]uint8, rows*cols)

	// Initialize candidates.
	for r := 0; r < rows; r++ {
		for c := 0; c < cols; c++ {
			candidates[r*cols+c] = candidatesFor(grid[r][c])
		}
	}

	// Solve.
	if !search(grid, candidates) {
		panic("no valid solution found")
	}

	// Convert solved candidates back to pipe characters.
	sum := 0

	for r := 0; r < rows; r++ {
		for c := 0; c < cols; c++ {
			if grid[r][c] == '#' {
				continue
			}

			mask := candidates[r*cols+c]

			if bitCount(mask) != 1 {
				panic("unresolved cell")
			}

			for s := 0; s < 6; s++ {
				if mask&(1<<s) != 0 {
					grid[r][c] = shapeChars[s]
					break
				}
			}

			sum += costs[grid[r][c]] * (1 + r + c*1000)
		}
	}

	return sum
}

// ------------------------------------
// Main
// ------------------------------------

func main() {
	grid := parseInput()
	res := part1(grid)
	fmt.Printf("The result for part one is: %d.\n", res)
	res = part2(grid)
	fmt.Printf("The result for part two is: %d.\n", res)
}
