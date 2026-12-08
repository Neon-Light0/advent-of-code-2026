package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func parseInput() map[int][]int {
	graph := make(map[int][]int)

	file, err := os.Open("input.txt")

	if err != nil {
		panic(err)
	}

	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := scanner.Text()
		line = strings.ReplaceAll(line, "-", ",")
		nodesStr := strings.Split(line, ",")
		nodes := []int{}

		for _, s := range nodesStr {

			n, err := strconv.Atoi(strings.TrimSpace(s))
			if err != nil {
				panic(err)
			}

			nodes = append(nodes, n)
		}

		for i := 1; i < len(nodes); i++ {
			_, found := graph[nodes[i]]

			if !found {
				graph[nodes[i]] = make([]int, 0)
			}

			_, found = graph[nodes[0]]

			if !found {
				graph[nodes[0]] = make([]int, 0)
			}

			graph[nodes[i]] = append(graph[nodes[i]], nodes[0])
			graph[nodes[0]] = append(graph[nodes[0]], nodes[i])
		}
	}

	if err := scanner.Err(); err != nil {
		panic(err)
	}

	return graph
}

func getCorners(graph map[int][]int) []int {
	corners := []int{}

	for key, val := range graph {
		if len(val) == 2 {
			corners = append(corners, key)
		}
	}

	return corners
}

func getShortestPath(graph map[int][]int, start int, dest int) []int {
	path := []int{}

	queue := []int{start}
	visited := make(map[int]bool)
	parent := make(map[int]int)

	visited[start] = true

	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]

		if current == dest {
			// Reconstruct path
			for node := dest; ; node = parent[node] {
				path = append([]int{node}, path...)
				if node == start {
					break
				}
			}
			return path
		}

		for _, neighbor := range graph[current] {
			if !visited[neighbor] {
				visited[neighbor] = true
				parent[neighbor] = current
				queue = append(queue, neighbor)
			}
		}
	}

	return path
}

func min(a, b int) int {
	if a < b {
		return a
	}

	return b
}

func getCommonVal(list1 []int, list2 []int, visited *map[int]bool) int {
	for _, val1 := range list1 {
		for _, val2 := range list2 {
			if val1 == val2 {
				if _, found := (*visited)[val1]; !found {
					(*visited)[val1] = true
					return val1
				}
			}
		}
	}

	panic("Nodes do not share any common node!")
}

func part1(graph map[int][]int) (int, [][]int) {
	corners := getCorners(graph)
	paths := [][]int{}
	width := 99999999999

	for i := 1; i < len(corners); i++ {
		path := getShortestPath(graph, corners[0], corners[i])
		paths = append(paths, path)
		width = min(width, len(path))
	}

	sides := [][]int{}

	for _, path := range paths {
		if len(path) == width {
			sides = append(sides, path)
		}
	}

	grid := [][]int{}
	grid = append(grid, sides[0])
	visited := map[int]bool{}

	for _, node := range sides[0] {
		visited[node] = true
	}

	for _, node := range sides[1] {
		visited[node] = true
	}

	for i := 1; i < width; i++ {
		grid = append(grid, make([]int, width))
		grid[len(grid)-1][0] = sides[1][i]
	}

	for i := 1; i < width; i++ {
		for j := 1; j < width; j++ {
			grid[i][j] = getCommonVal(graph[grid[i-1][j]], graph[grid[i][j-1]], &visited)
		}
	}

	return grid[width/2][width/2], grid
}

func part2(grid [][]int) []int {
	points := map[int][]int{}

	for i, row := range grid {
		for j, val := range row {
			if val == 1 {
				points[1] = []int{i, j}
			} else if val == 2 {
				points[2] = []int{i, j}
			} else if val == 3 {
				points[3] = []int{i, j}
			} else if val == 2026 {
				points[2026] = []int{i, j}
			}
		}
	}

	targets := map[int][]int{
		1: {47, 30},
		2: {29, 59},
		3: {56, 35},
	}

	transforms := [][2]int{
		{1, 1},   // Identity
		{-1, 1},  // Reflection X
		{1, -1},  // Reflection Y
		{-1, -1}, // Rotation 180
	}
	// Transform relative coordinates around point 1.
	for _, t := range transforms {
		for swap := 0; swap < 2; swap++ {
			transform := func(dx, dy int) (int, int) {
				if swap == 1 {
					dx, dy = dy, dx
				}
				return dx * t[0], dy * t[1]
			}

			matches := true

			for _, id := range []int{2, 3} {
				dx := points[id][0] - points[1][0]
				dy := points[id][1] - points[1][1]

				dx, dy = transform(dx, dy)

				if targets[1][0]+dx != targets[id][0] ||
					targets[1][1]+dy != targets[id][1] {
					matches = false
					break
				}
			}

			if matches {
				dx := points[2026][0] - points[1][0]
				dy := points[2026][1] - points[1][1]

				dx, dy = transform(dx, dy)

				return []int{
					targets[1][0] + dx,
					targets[1][1] + dy,
				}
			}
		}
	}

	panic("Can't find answer for part 2.")
}

func main() {
	graph := parseInput()
	res, grid := part1(graph)
	fmt.Printf("The answer to part 1 is: %d.\n", res)
	coord := part2(grid)
	fmt.Printf("The answer to part 2 is: %d,%d.\n", coord[0], coord[1])
}
