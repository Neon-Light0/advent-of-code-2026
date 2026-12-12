package main

import (
	"bufio"
	"fmt"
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

func part1(grids [][][]byte) int {
	robotPositions := [][]point{}

	for _, grid := range grids {
		positions := []point{}

		for i, row := range grid {
			for j, c := range row {
				if c == '@' {
					positions = append(positions, point{i, j})
				}
			}
		}

		robotPositions = append(robotPositions, positions)
	}

	result := 1

	for i, robotPositionPerGrid := range robotPositions {
		sum := 0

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

		result *= sum
	}

	return result
}

func main() {
	grids := parseInput()
	res := part1(grids)
	fmt.Printf("The result for part one is: %d.\n", res)
}
