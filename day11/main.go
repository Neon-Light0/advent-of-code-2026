package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
)

type instruction struct {
	op        string
	val       int
	cond      string
	threshold int
}

func parseInput() []instruction {
	file, err := os.Open("input.txt")

	if err != nil {
		panic(err)
	}

	scanner := bufio.NewScanner(file)
	instructions := []instruction{}

	for scanner.Scan() {
		line := scanner.Text()
		tokens := strings.Split(line, " ")
		instruction := instruction{}

		if tokens[3] == "+" {
			instruction.op = "add"
			var err error
			instruction.val, err = strconv.Atoi(tokens[4])

			if err != nil {
				panic(err)
			}
		} else {
			instruction.op = "sub"

			var err error
			instruction.val, err = strconv.Atoi(tokens[2])

			if err != nil {
				panic(err)
			}
		}

		if len(tokens) > 5 {
			if tokens[7] == "<" {
				instruction.cond = "less"
				var err error
				instruction.threshold, err = strconv.Atoi(tokens[8])

				if err != nil {
					panic(err)
				}
			} else {
				instruction.cond = "greater"
				var err error
				instruction.threshold, err = strconv.Atoi(tokens[8])

				if err != nil {
					panic(err)
				}
			}
		}

		instructions = append(instructions, instruction)
	}

	if err := scanner.Err(); err != nil {
		panic(err)
	}

	return instructions
}

func part1(instructions *[]instruction, target int) int {
	acc := target

	for _, instruction := range *instructions {
		if instruction.cond == "less" && !(acc < instruction.threshold) {
			continue
		} else if instruction.cond == "greater" && !(acc > instruction.threshold) {
			continue
		}

		switch instruction.op {
		case "add":
			acc += instruction.val
		case "sub":
			acc = instruction.val - acc
		}
	}

	return acc
}

type Interval struct {
	Low, High int
}

// intersect keeps the sub-interval satisfying the condition (or its negation if invertCond is true).
func intersect(iv Interval, cond string, threshold int, invertCond bool) (Interval, bool) {
	if cond == "" {
		if invertCond {
			return Interval{}, false // unconditional instructions are never skipped
		}
		return iv, true
	}

	// Determine effective constraint:
	// "less"              -> x <= threshold - 1
	// inverted "less"     -> x >= threshold
	// "greater"           -> x >= threshold + 1
	// inverted "greater"  -> x <= threshold
	if (cond == "less" && !invertCond) || (cond == "greater" && invertCond) {
		maxAllowed := threshold
		if cond == "less" {
			maxAllowed = threshold - 1
		}
		if iv.Low > maxAllowed {
			return Interval{}, false
		}
		if iv.High > maxAllowed {
			iv.High = maxAllowed
		}
		return iv, true
	}

	minAllowed := threshold
	if cond == "greater" {
		minAllowed = threshold + 1
	}
	if iv.High < minAllowed {
		return Interval{}, false
	}
	if iv.Low < minAllowed {
		iv.Low = minAllowed
	}
	return iv, true
}

func mergeIntervals(ivs []Interval) []Interval {
	if len(ivs) <= 1 {
		return ivs
	}
	sort.Slice(ivs, func(i, j int) bool {
		return ivs[i].Low < ivs[j].Low
	})
	merged := ivs[:1]
	for _, cur := range ivs[1:] {
		last := &merged[len(merged)-1]
		if cur.Low <= last.High+1 {
			if cur.High > last.High {
				last.High = cur.High
			}
		} else {
			merged = append(merged, cur)
		}
	}
	return merged
}

func part2(instructions []instruction, target int) int {
	valid := []Interval{{Low: target, High: target}}

	for i := len(instructions) - 1; i >= 0; i-- {
		inst := instructions[i]
		var next []Interval

		for _, iv := range valid {
			// Branch 1: Instruction executed -> undo op first, then check condition
			var pre Interval
			switch inst.op {
			case "add":
				pre = Interval{Low: iv.Low - inst.val, High: iv.High - inst.val}
			case "sub":
				pre = Interval{Low: inst.val - iv.High, High: inst.val - iv.Low}
			}
			if kept, ok := intersect(pre, inst.cond, inst.threshold, false); ok {
				next = append(next, kept)
			}

			// Branch 2: Instruction skipped -> keep values that fail the condition
			if kept, ok := intersect(iv, inst.cond, inst.threshold, true); ok {
				next = append(next, kept)
			}
		}

		valid = mergeIntervals(next)
	}

	count := 0
	for _, iv := range valid {
		count += iv.High - iv.Low + 1
	}
	return count
}

func main() {
	instructions := parseInput()
	//fmt.Println(instructions)
	res := part1(&instructions, 2026)
	fmt.Printf("The result for part one is: %d.\n", res)
	res = part2(instructions, 2026)
	fmt.Printf("The result for part two is: %d.\n", res)
}
