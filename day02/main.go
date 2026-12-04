package main

import (
	"fmt"
	"os"
	"slices"
	"strings"
	"unicode"
)

var positions = map[rune]int{
	'r': 0,
	'o': 1,
	'y': 2,
	'g': 3,
	'b': 4,
	'v': 5,
}

var priorities = map[rune]int{
	'r': 0,
	'v': 1,
	'b': 2,
	'g': 3,
	'y': 4,
	'o': 5,
}

func parseInput() string {
	data, err := os.ReadFile("./input.txt")
	if err != nil {
		panic(err)
	}

	return strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) {
			return -1
		}
		return r
	}, string(data))
}

func part1(input string) int {
	dist := 0
	curPos := 0

	for _, r := range input {
		diff := positions[r] - curPos

		if diff > 0 {
			dist += diff
		} else {
			dist += len(positions) + diff
		}

		//fmt.Printf("Moving from  to %c: distance %d\n", r, diff)
		curPos = positions[r]
	}

	return dist
}

func part2(input string) int {
	runes := []rune(input)
	slices.SortFunc(runes, func(a, b rune) int {
		return priorities[a] - priorities[b]
	})

	dist := part1(string(runes))
	return dist
}

func main() {
	instructions := parseInput()
	dist := part1(instructions)
	fmt.Printf("Part 1 - Total distance: %d\n", dist)
	dist = part2(instructions)
	fmt.Printf("Part 2 - Maximized distance after sorting: %d\n", dist)
}
