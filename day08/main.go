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

func solve(seed string, start, length int) string {
	s := seed

	for i := 0; len(s) < (start + length); i++ {
		subLength := i + 1
		parts := []rune(s[i : i+subLength])

		for j := 0; j < len(parts)/2; j++ {
			parts[j], parts[len(parts)-1-j] = parts[len(parts)-1-j], parts[j]
		}

		s += string(parts)
	}

	return s
}

func part1(seed string, start, length int) string {
	s := solve(seed, start, length)
	return s[start-1 : start-1+length]
}

func reverse(s string) string {
	b := []byte(s)

	for i, j := 0, len(b)-1; i < j; i, j = i+1, j-1 {
		b[i], b[j] = b[j], b[i]
	}

	return string(b)
}

func part2(seed string, start, length int) string {
	s := seed
	n := len(s)
	start += 100000000000000
	i := 0

	for ; n < start; i++ {
		n += i + 1
	}

	ls := reverse(part1(seed, i, i))
	return ls[start-(n-i)-1 : start-(n-i)-1+length]
}

func main() {
	seed, start, length := parseInput()
	res := part1(seed, start, length)
	fmt.Printf("The result for part 1 is: %s.\n", res)
	res = part2(seed, start, length)
	fmt.Printf("The result for part 2 is: %s.\n", res)
}
