package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Op int

const (
	add Op = iota
	multiply
	divide
	replace
	oct
	bksp
)

type command struct {
	operation Op
	payload1  int
	payload2  int
}

func getCommand(s string) command {
	if s == "oct" {
		return command{
			operation: oct,
			payload1:  0,
		}
	} else if s == "bksp" {
		return command{
			operation: bksp,
			payload1:  0,
		}
	} else if s[0] == '*' {
		num, err := strconv.Atoi(s[1:])

		if err != nil {
			panic(err)
		}

		return command{
			operation: multiply,
			payload1:  num,
		}
	} else if s[0] == '/' {
		num, err := strconv.Atoi(s[1:])

		if err != nil {
			panic(err)
		}

		return command{
			operation: divide,
			payload1:  num,
		}
	} else if strings.Contains(s, "->") {
		num1, err1 := strconv.Atoi(s[0:strings.Index(s, "->")])
		num2, err2 := strconv.Atoi(s[strings.Index(s, "->")+2:])

		if err1 != nil {
			panic(err1)
		} else if err2 != nil {
			panic(err2)
		}

		return command{
			operation: replace,
			payload1:  num1,
			payload2:  num2,
		}
	}

	num, err := strconv.Atoi(s)

	if err != nil {
		panic(err)
	}

	return command{
		operation: add,
		payload1:  num,
		payload2:  0,
	}
}

func parseInput() []command {
	file, err := os.Open("input.txt")

	if err != nil {
		panic(err)
	}

	scanner := bufio.NewScanner(file)
	instructions := []string{}

	for scanner.Scan() {
		line := scanner.Text()
		instructions = append(instructions, strings.Split(line, " ")...)
	}

	if err := scanner.Err(); err != nil {
		panic(err)
	}

	commands := []command{}

	for _, instruction := range instructions {
		commands = append(commands, getCommand(instruction[1:len(instruction)-1]))
	}

	return commands
}

func handleCommand(command command, val int) int {
	switch command.operation {
	case add:
		numStr := strconv.Itoa(val) + strconv.Itoa(command.payload1)
		num, err := strconv.Atoi(numStr)

		if err != nil {
			panic(err)
		}

		val = num
	case multiply:
		val *= command.payload1
	case divide:
		val /= command.payload1
	case replace:
		numStr := strconv.Itoa(val)
		target := strconv.Itoa(command.payload1)
		replacement := strconv.Itoa(command.payload2)
		numStr = strings.ReplaceAll(numStr, target, replacement)
		num, err := strconv.Atoi(numStr)

		if err != nil {
			panic(err)
		}

		val = num
	case oct:
		numStr := strconv.FormatInt(int64(val), 8)

		num, err := strconv.Atoi(numStr)

		if err != nil {
			panic(err)
		}

		val = num
	case bksp:
		val = val / 10
	}

	return val
}

func solve(commands *[]command, depth int, current int, vals *map[int]bool) {
	if depth <= 0 {
		return
	}

	for _, cmd := range *commands {
		next := handleCommand(cmd, current)

		if next >= 10000 {
			next = current
		}

		(*vals)[next] = true

		// if _, exists := (*vals)[next]; exists {
		// 	continue
		// } else {
		// }

		solve(commands, depth-1, next, vals)
	}
}

func part1(commands []command) int {
	vals := map[int]bool{}

	solve(&commands, 3, 0, &vals)

	num := 0

	for key := range vals {
		num += key
	}

	return num
}

func solve2(commands []command) int {
	visited := make(map[int]bool)
	queue := []int{0}

	visited[0] = true

	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]

		for _, cmd := range commands {
			next := handleCommand(cmd, current)

			// Four-digit display limit.
			if next > 9999 {
				continue
			}

			// Already explored.
			if visited[next] {
				continue
			}

			visited[next] = true
			queue = append(queue, next)
		}
	}

	sum := 0
	for value := range visited {
		sum += value
	}

	return sum
}

func part2(commands []command) int {
	return solve2(commands)
}

func main() {
	commands := parseInput()
	total := part1(commands)
	fmt.Printf("The answer to part 1 is: %d\n", total)
	total = part2(commands)
	fmt.Printf("The answer to part 2 is: %d\n", total)
}
