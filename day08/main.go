package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func parseInput() (string, int, int) {
	file, err := os.Open("input.txt")

	if err != nil {
		panic(err)
	}

	scanner := bufio.NewScanner(file)
	seed := ""
	start := 0
	length := 0

	for scanner.Scan() {
		line := scanner.Text()

		if strings.Contains(line, "Seed:") {
			tokens := strings.Split(line, " ")
			seed = tokens[1]
		} else if strings.Contains(line, "start") {
			tokens := strings.Split(line, " ")
			start, err = strconv.Atoi(tokens[2])

			if err != nil {
				panic(err)
			}
		} else if strings.Contains(line, "length") {
			tokens := strings.Split(line, " ")
			length, err = strconv.Atoi(tokens[2])

			if err != nil {
				panic(err)
			}
		}
	}

	if err := scanner.Err(); err != nil {
		panic(err)
	}

	return seed, start, length
}

func min(a, b int) int {
	if a < b {
		return a
	}

	return b
}

func part1(seed string, start, length int) string {
	s := seed

	for i := 0; len(s) < (start + length); i++ {
		subLength := i + 1
		parts := []rune(s[i : i+subLength])

		for j := 0; j < len(parts)/2; j++ {
			parts[j], parts[len(parts)-1-j] = parts[len(parts)-1-j], parts[j]
		}

		s += string(parts)
	}

	return s[start-1 : start-1+length]
}

func part2(seed string, start, length int) string {
	return part1(seed, start+100000000000000, length)
}

func main() {
	seed, start, length := parseInput()
	res := part1(seed, start, length)
	fmt.Printf("The result for part 1 is: %s.\n", res)
	res = part2(seed, start, length)
	fmt.Printf("The result for part 2 is: %s.\n", res)
}
