// Package main provides the solutions for Advent of Code 2026 day 01.
package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"slices"
	"sort"
)

func main() {
	fmt.Println("--- Day 1 ---")
	fmt.Println()

	input, error := os.ReadFile("input.txt")
	if error != nil {
		panic(error)
	}

	Part1(string(input))
	Part2(string(input))
}

// Part1 solves the first part of Advent of Code 2026 day 01.
func Part1(input string) int {
	fmt.Println("Solution for part 1:")
	fmt.Println("- Identify the three most common IDs in the list")

	counts := make(map[int]int)
	grouped := make(map[int][]int)

	scanner := bufio.NewScanner(strings.NewReader(input))

	for scanner.Scan() {
		num, err := strconv.Atoi(scanner.Text())
		if err != nil {
			panic(err)
		}

		oldCount := counts[num]

		// Remove from previous frequency group
		if oldCount > 0 {
			grouped[oldCount] = slices.DeleteFunc(
				grouped[oldCount],
				func(n int) bool { return n == num },
			)
		}

		// Increment count
		counts[num]++

		// Add to new frequency group
		grouped[counts[num]] = append(grouped[counts[num]], num)
	}

	if err := scanner.Err(); err != nil {
		panic(err)
	}

	// Find the three most common IDs
	frequencies := make([]int, 0, len(grouped))
	topThree := []int{}

	for frequency := range grouped {
		frequencies = append(frequencies, frequency)
	}

	sort.Sort(sort.Reverse(sort.IntSlice(frequencies)))


	for _, frequency := range frequencies {
		for _, num := range grouped[frequency] {
			if len(topThree) == 3 {
				break
			}
			topThree = append(topThree, num)
		}

		if len(topThree) == 3 {
			break
		}
	}

	fmt.Println(topThree)
	
	result := 1
	for _, num := range topThree {
		result *= num
	}

	fmt.Println("⭐️ " + strconv.Itoa(result))
	return result
}

// Part2 solves the second part of Advent of Code 2026 day 01.
func Part2(input string) int {
	fmt.Println("Solution for part 2:")
	fmt.Println("🚧 WIP")

	counts := make(map[int]int)
	grouped := make(map[int][]int)

	scanner := bufio.NewScanner(strings.NewReader(input))

	for scanner.Scan() {
		num, err := strconv.Atoi(scanner.Text())
		if err != nil {
			panic(err)
		}

		oldCount := counts[num]

		// Remove from previous frequency group
		if oldCount > 0 {
			grouped[oldCount] = slices.DeleteFunc(
				grouped[oldCount],
				func(n int) bool { return n == num },
			)
		}

		// Increment count
		counts[num]++

		// Add to new frequency group
		grouped[counts[num]] = append(grouped[counts[num]], num)
	}

	if err := scanner.Err(); err != nil {
		panic(err)
	}

	// Find the three leas common IDs
	frequencies := make([]int, 0, len(grouped))
	bottomThree := []int{}

	for frequency := range grouped {
		frequencies = append(frequencies, frequency)
	}

	sort.Sort(sort.IntSlice(frequencies))


	for _, frequency := range frequencies {
		for _, num := range grouped[frequency] {
			if len(bottomThree) == 3 {
				break
			}
			bottomThree = append(bottomThree, num)
		}

		if len(bottomThree) == 3 {
			break
		}
	}

	fmt.Println(bottomThree)
	
	result := 1
	for _, num := range bottomThree {
		result *= num
	}

	fmt.Println("⭐️ " + strconv.Itoa(result))
	return result
}
