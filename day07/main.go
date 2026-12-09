package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type reloc struct {
	from string
	x    int
	y    int
}

func parseInput() (map[string][2]int, map[string]reloc, map[string][2]string) {
	file, err := os.Open("input.txt")

	if err != nil {
		panic(err)
	}

	scanner := bufio.NewScanner(file)
	locations := map[string][2]int{}
	relativeLocations := map[string]reloc{}
	midLocations := map[string][2]string{}

	for scanner.Scan() {
		line := scanner.Text()
		line = strings.ReplaceAll(line, ",", " ")
		tokens := strings.Split(line, " ")
		//fmt.Println(tokens)

		if strings.Contains(line, "is at") {
			x, err1 := strconv.Atoi(tokens[3])

			if err1 != nil {
				panic(err1)
			}

			y, err2 := strconv.Atoi(tokens[4])

			if err2 != nil {
				panic(err2)
			}

			locations[tokens[0]] = [2]int{x, y}
		} else if strings.Contains(line, "from") {
			x, err1 := strconv.Atoi(tokens[2])

			if err1 != nil {
				panic(err1)
			}

			y, err2 := strconv.Atoi(tokens[3])

			if err2 != nil {
				panic(err2)
			}

			relativeLocations[tokens[0]] = reloc{
				from: tokens[5],
				x:    x,
				y:    y,
			}
		} else if strings.Contains(line, "between") {
			midLocations[tokens[0]] = [2]string{tokens[3], tokens[5]}
		}
	}

	if err := scanner.Err(); err != nil {
		panic(err)
	}

	return locations, relativeLocations, midLocations
}

func helper(locations *map[string][2]int, relativeLocations *map[string]reloc, midLocations *map[string][2]string, edges *map[string][]string, visited *map[string]bool, node *string) [2]int {
	if _, found := (*visited)[*node]; found {
		return [2]int{0, 0}
	}

	(*visited)[*node] = true

	if coord, found := (*locations)[*node]; found {
		return coord
	} else if targets, found := (*edges)[*node]; found {
		if len(targets) == 1 {
			res := helper(locations, relativeLocations, midLocations, edges, visited, &targets[0])
			return [2]int{res[0] + (*relativeLocations)[*node].x, res[1] + (*relativeLocations)[*node].y}
		} else {
			res1 := helper(locations, relativeLocations, midLocations, edges, visited, &targets[0])
			res2 := helper(locations, relativeLocations, midLocations, edges, visited, &targets[1])
			return [2]int{(res1[0] + res2[0]) / 2, (res1[1] + res2[1]) / 2}
		}
	}

	panic("Unable to find an answer for part 1.")
}

func part1(locations map[string][2]int, relativeLocations map[string]reloc, midLocations map[string][2]string, target string) [2]int {
	edges := map[string][]string{}

	for key, val := range relativeLocations {
		from := val.from

		edges[key] = []string{from}
	}

	for key, val := range midLocations {
		edges[key] = []string{val[0], val[1]}
	}

	visited := map[string]bool{}
	res := helper(&locations, &relativeLocations, &midLocations, &edges, &visited, &target)
	return res
}

func helper2(locations *map[string][2]int, relativeLocations *map[string]reloc, midLocations *map[string][2]string, edges *map[string][]string, visited *map[string]bool, node *string) ([2]int, bool) {
	if _, found := (*visited)[*node]; found {
		return [2]int{0, 0}
	}

	(*visited)[*node] = true

	if coord, found := (*locations)[*node]; found {
		return coord
	} else if targets, found := (*edges)[*node]; found {
		if len(targets) == 1 {
			res := helper(locations, relativeLocations, midLocations, edges, visited, &targets[0])
			return [2]int{res[0] + (*relativeLocations)[*node].x, res[1] + (*relativeLocations)[*node].y}
		} else {
			res1 := helper(locations, relativeLocations, midLocations, edges, visited, &targets[0])
			res2 := helper(locations, relativeLocations, midLocations, edges, visited, &targets[1])
			return [2]int{(res1[0] + res2[0]) / 2, (res1[1] + res2[1]) / 2}
		}
	}

	panic("Unable to find an answer for part 1.")
}

func part2(locations map[string][2]int, relativeLocations map[string]reloc, midLocations map[string][2]string, target string) [2]int {
	edges := map[string][]string{}

	for key, val := range relativeLocations {
		from := val.from

		edges[from] = []string{key}
	}

	for key, val := range midLocations {
		edges[key] = []string{val[0], val[1]}
	}

	for key, _ := range locations {
		visited := map[string]bool{}
		res, status := helper(&locations, &relativeLocations, &midLocations, &edges, &visited, &key)

		if status {
			return res
		}
	}

	panic("Unable to find the result for part 2.")
}

func main() {
	locations, relativeLocations, midLocations := parseInput()
	res := part1(locations, relativeLocations, midLocations, "SHOVEL")
	fmt.Printf("The answer to part 1 is: %d, %d.\n", res[0], res[1])
	res = part1(locations, relativeLocations, midLocations, "X")
	fmt.Printf("The answer to part 2 is: %d, %d.\n", res[0], res[1])
}
