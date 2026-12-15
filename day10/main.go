package main

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"sort"
)

type point struct {
	x int
	y int
}

type node struct {
	pos  point
	dist int
}

var directions = [4]point{
	{1, 0},
	{-1, 0},
	{0, 1},
	{0, -1},
}

func parseInput() [][][]byte {
	file, err := os.Open("input.txt")

	if err != nil {
		panic(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	grids := [][][]byte{}
	grid := [][]byte{}

	for scanner.Scan() {
		line := scanner.Text()

		if line == "" {
			grids = append(grids, grid)
			grid = [][]byte{}
			continue
		}

		grid = append(grid, []byte(line))
	}

	if err := scanner.Err(); err != nil {
		panic(err)
	}

	if len(grid) > 0 {
		grids = append(grids, grid)
	}

	return grids
}

func printGrids(grids [][][]byte) {
	for _, grid := range grids {
		for _, line := range grid {
			fmt.Println(string(line))
		}

		fmt.Println()
	}
}

func getStartingPositions(grids [][][]byte) [][]point {
	startingPositions := [][]point{}

	for _, grid := range grids {
		positions := []point{}

		for i, row := range grid {
			for j, c := range row {
				if c == '@' {
					positions = append(positions, point{i, j})
				}
			}
		}

		startingPositions = append(startingPositions, positions)
	}

	return startingPositions
}

func part1(grids [][][]byte) (int, [][]point) {
	robotPositions := getStartingPositions(grids)
	endPositions := [][]point{}

	result := 1

	for i, robotPositionPerGrid := range robotPositions {
		sum := 0
		gridEndPositions := []point{}

		for _, robotPosition := range robotPositionPerGrid {
			//fmt.Println(robotPosition)

			queue := []node{
				{
					pos:  point{x: robotPosition.x, y: robotPosition.y},
					dist: 0,
				},
			}

			visited := map[point]bool{}

			for len(queue) > 0 {
				front := queue[0]

				if grids[i][front.pos.x][front.pos.y] == 'S' {
					sum += front.dist
					gridEndPositions = append(gridEndPositions, point{front.pos.x, front.pos.y})
					break
				}

				queue = queue[1:]
				visited[front.pos] = true

				for _, dir := range directions {
					next := point{front.pos.x + dir.x, front.pos.y + dir.y}

					if next.x < 0 || next.x >= len(grids[i]) ||
						next.y < 0 || next.y >= len(grids[i][next.x]) {
						continue
					}

					if visited[next] {
						continue
					}

					c := grids[i][next.x][next.y]

					if c != '.' && c != 'S' {
						continue
					}

					queue = append(queue, node{next, front.dist + 1})
				}

				sort.Slice(queue, func(i, j int) bool {
					return queue[i].dist < queue[j].dist
				})
			}
		}

		endPositions = append(endPositions, gridEndPositions)
		result *= sum
	}

	return result, endPositions
}

func part2(grids [][][]byte, endPositions [][]point) int {
	result := 1
	startingPositionsArr := getStartingPositions(grids)

	if len(endPositions) != len(startingPositionsArr) {
		panic("Starting and ending positions size mismatched.")
	}

	for i, startingPositions := range startingPositionsArr {
		result *= minimumBroadcastInstructions(grids[i], startingPositions)
	}

	return result
}

type searchState struct {
	positions []point
	cost      int
	priority  int
}

type shelterDistances struct {
	gridWidth  int
	gridHeight int
	grid       [][]byte
	distances  [][]int
	shelters   []point
}

func newShelterDistances(grid [][]byte) shelterDistances {
	width := len(grid[0])
	height := len(grid)
	distances := [][]int{}
	shelters := []point{}

	for i, row := range grid {
		for j, c := range row {
			if c == 'S' {
				shelters = append(shelters, point{i, j})
			}
		}
	}

	for _, shelter := range shelters {
		dist := make([]int, width*height)
		for i := range dist {
			dist[i] = -1
		}

		queue := []node{{pos: shelter, dist: 0}}
		dist[shelter.x*width+shelter.y] = 0

		for len(queue) > 0 {
			current := queue[0]
			queue = queue[1:]

			for _, direction := range directions {
				next := point{current.pos.x + direction.x, current.pos.y + direction.y}
				if next.x < 0 || next.x >= height || next.y < 0 || next.y >= width {
					continue
				}
				if grid[next.x][next.y] == '#' {
					continue
				}

				index := next.x*width + next.y
				if dist[index] >= 0 {
					continue
				}

				dist[index] = current.dist + 1
				queue = append(queue, node{pos: next, dist: current.dist + 1})
			}
		}

		distances = append(distances, dist)
	}

	return shelterDistances{
		gridWidth:  width,
		gridHeight: height,
		grid:       grid,
		distances:  distances,
		shelters:   shelters,
	}
}

func stateKey(positions []point) string {
	key := make([]byte, 4*len(positions))
	for i, position := range positions {
		key[4*i] = byte(position.x)
		key[4*i+1] = byte(position.x >> 8)
		key[4*i+2] = byte(position.y)
		key[4*i+3] = byte(position.y >> 8)
	}
	return string(key)
}

func (d shelterDistances) heuristic(positions []point) int {
	if len(positions) > len(d.shelters) {
		return math.MaxInt
	}

	robotShelterDistances := make([][]int, len(positions))
	for i, position := range positions {
		index := position.x*d.gridWidth + position.y
		robotShelterDistances[i] = make([]int, len(d.shelters))

		for shelterIndex, distances := range d.distances {
			robotShelterDistances[i][shelterIndex] = distances[index]
		}
	}

	low, high := 0, len(d.shelters)*d.gridWidth*d.gridHeight
	for low < high {
		middle := low + (high-low)/2
		if canAssignShelters(robotShelterDistances, middle) {
			high = middle
		} else {
			low = middle + 1
		}
	}

	if low == len(d.shelters)*d.gridWidth*d.gridHeight {
		return math.MaxInt
	}
	return low
}

func canAssignShelters(distances [][]int, limit int) bool {
	matchedRobot := make([]int, len(distances[0]))
	for i := range matchedRobot {
		matchedRobot[i] = -1
	}

	var augment func(int, []bool) bool
	augment = func(robot int, visited []bool) bool {
		for shelter, distance := range distances[robot] {
			if distance < 0 || distance > limit || visited[shelter] {
				continue
			}
			visited[shelter] = true

			if matchedRobot[shelter] == -1 || augment(matchedRobot[shelter], visited) {
				matchedRobot[shelter] = robot
				return true
			}
		}
		return false
	}

	for robot := range distances {
		if !augment(robot, make([]bool, len(distances[0]))) {
			return false
		}
	}

	return true
}

func (d shelterDistances) isGoal(positions []point) bool {
	if len(positions) != len(d.shelters) {
		return false
	}

	for _, position := range positions {
		if d.grid[position.x][position.y] != 'S' {
			return false
		}
	}
	return true
}

func moveRobots(grid [][]byte, positions []point, direction point) []point {
	nextPositions := make([]point, len(positions))

	for i, position := range positions {
		next := point{position.x + direction.x, position.y + direction.y}
		if next.x < 0 || next.x >= len(grid) || next.y < 0 || next.y >= len(grid[next.x]) ||
			grid[next.x][next.y] == '#' {
			next = position
		}

		nextPositions[i] = next
	}

	sort.Slice(nextPositions, func(i, j int) bool {
		if nextPositions[i].x == nextPositions[j].x {
			return nextPositions[i].y < nextPositions[j].y
		}
		return nextPositions[i].x < nextPositions[j].x
	})

	return nextPositions
}

func minimumBroadcastInstructions(grid [][]byte, startingPositions []point) int {
	distances := newShelterDistances(grid)
	if len(startingPositions) != len(distances.shelters) {
		panic("The number of robots and shelters differs.")
	}

	sort.Slice(startingPositions, func(i, j int) bool {
		if startingPositions[i].x == startingPositions[j].x {
			return startingPositions[i].y < startingPositions[j].y
		}
		return startingPositions[i].x < startingPositions[j].x
	})

	start := &searchState{
		positions: startingPositions,
		cost:      0,
		priority:  distances.heuristic(startingPositions),
	}

	queue := []*searchState{start}
	bestCost := map[string]int{stateKey(startingPositions): 0}
	heuristicCache := map[string]int{}

	for len(queue) > 0 {
		sort.Slice(queue, func(i, j int) bool {
			if queue[i].priority == queue[j].priority {
				return queue[i].cost < queue[j].cost
			}
			return queue[i].priority < queue[j].priority
		})

		current := queue[0]
		queue = queue[1:]
		key := stateKey(current.positions)
		if current.cost != bestCost[key] {
			continue
		}

		if distances.isGoal(current.positions) {
			return current.cost
		}

		for _, direction := range directions {
			nextPositions := moveRobots(grid, current.positions, direction)

			nextKey := stateKey(nextPositions)
			nextCost := current.cost + 1
			if previous, ok := bestCost[nextKey]; ok && previous <= nextCost {
				continue
			}

			heuristic, ok := heuristicCache[nextKey]
			if !ok {
				heuristic = distances.heuristic(nextPositions)
				heuristicCache[nextKey] = heuristic
			}
			if heuristic == math.MaxInt {
				continue
			}

			bestCost[nextKey] = nextCost
			queue = append(queue, &searchState{
				positions: nextPositions,
				cost:      nextCost,
				priority:  nextCost + heuristic,
			})
		}
	}

	panic("No broadcast instruction sequence reaches all shelters.")
}

func main() {
	grids := parseInput()
	res, endPositions := part1(grids)
	fmt.Printf("The result for part one is: %d.\n", res)
	res = part2(grids, endPositions)
	fmt.Printf("The result for part two is: %d.\n", res)
}
