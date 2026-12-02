// Package main provides the solutions for Advent of Code 2026 day 01.
package main

import (
	"bufio"
	"fmt"
	"os"
	"slices"
	"sort"
	"strconv"
	"strings"
)


func main() {
	fmt.Println("--- Day 1 ---")
	fmt.Println()

	input, err := os.ReadFile("input.txt")
	if err != nil {
		panic(err)
	}

	Part1(string(input))
	Part2(string(input))
}

// Part1 solves the first part of Advent of Code 2026 day 01.
func Part1(input string) int {
	fmt.Println("Solution for part 1:")
	fmt.Println("- Identify the three most common IDs in the list")

	grouped := groupByFrequency(input)
	selected := selectThree(grouped, true)

	return multiplyResult(selected)
}

// Part2 solves the second part of Advent of Code 2026 day 01.
func Part2(input string) int {
	fmt.Println("Solution for part 2:")
	fmt.Println("- Identify the three least common IDs in the list")

	grouped := groupByFrequency(input)
	selected := selectThree(grouped, false)

	return multiplyResult(selected)
}

// groupByFrequency counts occurrences of each ID and groups IDs by frequency.
func groupByFrequency(input string) map[int][]int {
	counts := make(map[int]int)
	grouped := make(map[int][]int)

	scanner := bufio.NewScanner(strings.NewReader(input))

	for scanner.Scan() {
		num, err := strconv.Atoi(scanner.Text())
		if err != nil {
			panic(err)
		}

		oldCount := counts[num]

		if oldCount > 0 {
			grouped[oldCount] = slices.DeleteFunc(
				grouped[oldCount],
				func(n int) bool { return n == num },
			)
		}

		counts[num]++
		grouped[counts[num]] = append(grouped[counts[num]], num)
	}

	if err := scanner.Err(); err != nil {
		panic(err)
	}

	return grouped
}

// selectThree returns the three IDs with the highest or lowest frequencies.
func selectThree(grouped map[int][]int, highest bool) []int {
	frequencies := make([]int, 0, len(grouped))
	selected := []int{}

	for frequency := range grouped {
		frequencies = append(frequencies, frequency)
	}

	if highest {
		sort.Sort(sort.Reverse(sort.IntSlice(frequencies)))
	} else {
		sort.Ints(frequencies)
	}

	for _, frequency := range frequencies {
		for _, num := range grouped[frequency] {
			if len(selected) == 3 {
				return selected
			}
			selected = append(selected, num)
		}
	}

	return selected
}

// multiplyResult multiplies and prints the selected IDs and their product.
func multiplyResult(selected []int) int {
	fmt.Println(selected)

	result := 1
	for _, num := range selected {
		result *= num
	}

	fmt.Println("⭐️ " + strconv.Itoa(result))
	return result
}
