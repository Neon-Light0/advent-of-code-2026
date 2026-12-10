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

var dirs = map[string][]int{
	"down":  {1, 0},
	"up":    {-1, 0},
	"right": {0, 1},
	"left":  {0, -1},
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
		grid = append(grid, append([]byte(nil), line...))
	}

	if err := scanner.Err(); err != nil {
		panic(err)
	}

	return grid
}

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

				for key, val := range dirs {
					k, l := i+val[0], j+val[1]

					if k < 0 || k >= len(grid) || l < 0 || l >= len(row) {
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

				if len(goodDirs) == 2 {
					if goodDirs["up"] && goodDirs["down"] {
						grid[i][j] = '|'
						changes++
					} else if goodDirs["left"] && goodDirs["right"] {
						grid[i][j] = '-'
						changes++
					} else if goodDirs["down"] && goodDirs["right"] {
						grid[i][j] = 'F'
						changes++
					} else if goodDirs["left"] && goodDirs["down"] {
						grid[i][j] = '7'
						changes++
					} else if goodDirs["up"] && goodDirs["right"] {
						grid[i][j] = 'L'
						changes++
					} else if goodDirs["up"] && goodDirs["left"] {
						grid[i][j] = 'J'
						changes++
					}
				} else if len(goodDirs) == 1 && len(anyDirs) == 1 {
					newDirs := map[string]bool{}

					for key, _ := range goodDirs {
						newDirs[key] = true
					}

					for key, _ := range anyDirs {
						newDirs[key] = true
					}

					if newDirs["up"] && newDirs["down"] {
						grid[i][j] = '|'
						changes++
					} else if newDirs["left"] && newDirs["right"] {
						grid[i][j] = '-'
						changes++
					} else if newDirs["down"] && newDirs["right"] {
						grid[i][j] = 'F'
						changes++
					} else if newDirs["left"] && newDirs["down"] {
						grid[i][j] = '7'
						changes++
					} else if newDirs["up"] && newDirs["right"] {
						grid[i][j] = 'L'
						changes++
					} else if newDirs["up"] && newDirs["left"] {
						grid[i][j] = 'J'
						changes++
					}
				} else if len(goodDirs) == 0 && len(anyDirs) == 2 {
					if anyDirs["up"] && anyDirs["down"] {
						grid[i][j] = '|'
						changes++
					} else if anyDirs["left"] && anyDirs["right"] {
						grid[i][j] = '-'
						changes++
					} else if anyDirs["down"] && anyDirs["right"] {
						grid[i][j] = 'F'
						changes++
					} else if anyDirs["left"] && anyDirs["down"] {
						grid[i][j] = '7'
						changes++
					} else if anyDirs["up"] && anyDirs["right"] {
						grid[i][j] = 'L'
						changes++
					} else if anyDirs["up"] && anyDirs["left"] {
						grid[i][j] = 'J'
						changes++
					}
				}
			}
		}
	}

	// for _, row := range grid {
	// 	fmt.Println(string(row))
	// }

	sum := 0

	for i, row := range grid {
		for j, c := range row {
			if c == '.' || c == '#' {
				continue
			}

			base := costs[c]
			sum += base * (1 + i + j*1000)
		}
	}

	return sum
}

func part2(grid [][]byte) int {
	return 0
}

func main() {
	grid := parseInput()
	res := part1(grid)
	fmt.Printf("The result for part one is: %d.\n", res)
	res = part2(grid)
	fmt.Printf("The result for part two is: %d.", res)
}
