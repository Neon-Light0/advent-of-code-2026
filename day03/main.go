package main

import (
	"bufio"
	"fmt"
	"os"
)

func min(a, b int) int {
	if a < b {
		return a
	} else {
		return b
	}
}

func max(a, b int) int {
	if a > b {
		return a
	} else {
		return b
	}
}

func parseInput() []string {
	file, err := os.Open(".\\input.txt")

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
	count := 0

	for i, line := range lines {
		for j, char := range line {
			if char == '#' {
				width := min(len(line)-i-1, len(lines)-j-1)

				for k := 1; k <= width; k++ {
					topRight := lines[i][j+k]
					bottomRight := lines[i+k][j]
					bottomLeft := lines[i+k][j+k]

					if topRight == '#' && bottomRight == '#' && bottomLeft == '#' {
						count++
					}
				}
			}
		}
	}

	return count
}

func part2(lines []string) int {
	count := 0
	tries := max(len(lines), len(lines[0]))

	for i, line := range lines {
		for j, char := range line {
			if char != '#' {
				continue
			}

			for k := -tries; k <= tries; k++ {
				for l := -tries; l <= tries; l++ {
					if k == 0 && l == 0 {
						continue
					}

					vec1 := [2]int{i + k, j + l}
					vec2 := [2]int{i + l, j - k}
					vec3 := [2]int{i + k + l, j + l - k}

					if vec1[0] >= 0 && vec1[0] < len(lines) && vec1[1] >= 0 && vec1[1] < len(lines[0]) &&
						vec2[0] >= 0 && vec2[0] < len(lines) && vec2[1] >= 0 && vec2[1] < len(lines[0]) &&
						vec3[0] >= 0 && vec3[0] < len(lines) && vec3[1] >= 0 && vec3[1] < len(lines[0]) {

						if lines[vec1[0]][vec1[1]] == '#' && lines[vec2[0]][vec2[1]] == '#' && lines[vec3[0]][vec3[1]] == '#' {
							count++
						}
					}
				}
			}
		}
	}

	return count / 4 // Each square is counted 4 times, once for each corner
}

func main() {
	lines := parseInput()
	count := part1(lines)
	fmt.Println("Part 1:", count)
	count = part2(lines)
	fmt.Println("Part 2:", count)
}
