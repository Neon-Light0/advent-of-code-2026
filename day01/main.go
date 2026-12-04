package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
)

func parseInput() []int {
	nums := []int{}
	file, err := os.Open(".\\input.txt")

	if err != nil {
		panic("Unable to open input file.")
	}

	defer file.Close()

	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := scanner.Text()

		if line == "" {
			continue
		}

		num, err := strconv.Atoi(line)

		if err != nil {
			panic(fmt.Sprintf("Unable to parse %q: %v", line, err))
		}

		nums = append(nums, num)
	}

	if err := scanner.Err(); err != nil {
		panic(err)
	}

	fmt.Println("Input parsed successfully")
	fmt.Println("Input values:")
	fmt.Println(nums)
	return nums
}

func part1(nums []int) {
	freq := make(map[int]int)

	for _, num := range nums {
		freq[num]++
	}

	max1 := [2]int{0, 0}
	max2 := [2]int{0, 0}
	max3 := [2]int{0, 0}

	for num, count := range freq {
		if count > max1[1] {
			max3 = max2
			max2 = max1
			max1 = [2]int{num, count}
		} else if count > max2[1] {
			max3 = max2
			max2 = [2]int{num, count}
		} else if count > max3[1] {
			max3 = [2]int{num, count}
		}
	}

	fmt.Printf("The three most common numbers are:\n")
	fmt.Printf("1. %d (appears %d times)\n", max1[0], max1[1])
	fmt.Printf("2. %d (appears %d times)\n", max2[0], max2[1])
	fmt.Printf("3. %d (appears %d times)\n", max3[0], max3[1])
	fmt.Printf("Multiply together the three IDs which appear most often gives: %d\n", max1[0]*max2[0]*max3[0])
}

func part2(nums []int) {
	freq := make(map[int]int)

	for _, num := range nums {
		freq[num]++
	}

	min1 := [2]int{0, 999999}
	min2 := [2]int{0, 999999}
	min3 := [2]int{0, 999999}

	for num, count := range freq {
		if count < min1[1] {
			min3 = min2
			min2 = min1
			min1 = [2]int{num, count}
		} else if count < min2[1] {
			min3 = min2
			min2 = [2]int{num, count}
		} else if count < min3[1] {
			min3 = [2]int{num, count}
		}
	}

	fmt.Printf("The three least common numbers are:\n")
	fmt.Printf("1. %d (appears %d times)\n", min1[0], min1[1])
	fmt.Printf("2. %d (appears %d times)\n", min2[0], min2[1])
	fmt.Printf("3. %d (appears %d times)\n", min3[0], min3[1])
	fmt.Printf("Multiply together the three IDs which appear least often gives: %d\n", min1[0]*min2[0]*min3[0])
}

func main() {
	nums := parseInput()
	part1(nums)
	part2(nums)
}
