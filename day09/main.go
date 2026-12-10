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
		grid = append(grid, line)
	}

	if err := scanner.Err(); err != nil {
		panic(err)
	}

	return grid
}

func part1(grid [][]byte) {
	changes := 1

	for changes > 0 {
		for i, row := range grid {
			for j, c := range row {
				if c == '.' {

				}
			}
		}

		changes = 0
	}

}

func main() {
	grid := parseInput()

	for _, row := range grid {
		fmt.Println(string(row))
	}

}
