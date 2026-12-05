package main

import (
	"bufio"
	"fmt"
	"os"
)

func min(a, b int) int {
	if a < b {
		return a
	}

	return b
}

func parseInput() []string {
	file, err := os.Open("input.txt")

	if err != nil {
		panic(err)
	}

	scanner := bufio.NewScanner(file)
	lines := []string{}

	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}

	if err := scanner.Err(); err != nil {
		panic(err)
	}

	return lines
}

func part1(lines []string) int {
	sum := 0

	for _, line := range lines {
		pattern := []rune("")

		for j := 1; j <= len(line); j++ {
			matched := true

			for k := 0; k < len(line); k += j {
				if k == 0 {
					pattern = []rune(line[k:min(len(line), k+j)])
					continue
				}

				curPattern := line[k:min(len(line), k+j)]

				for i, char := range curPattern {
					if char == '?' {
						continue
					} else if pattern[i] == '?' {
						pattern[i] = char
						continue
					}

					if pattern[i] != char {
						matched = false
						break
					}
				}
			}

			if matched {
				sum += j
				break
			}
		}
	}

	return sum
}

func part2(lines []string) int {
	s := ""

	for _, line := range lines {
		s += line
	}

	input := []string{s}

	sum := part1(input)
	return sum
}

func main() {
	lines := parseInput()
	result := part1(lines)
	fmt.Printf("The result for part 1 is: %d\n", result)
	result2 := part2(lines)
	fmt.Printf("The result for part 2 is: %d\n", result2)
}
