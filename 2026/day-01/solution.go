// Package main provides the solutions for Advent of Code 2026 day 01.
package main

import (
	"fmt"
	"os"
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
func Part1(input string) {
	fmt.Println("Solution for part 1:")
	fmt.Println("🚧 unimplemented")
}

// Part2 solves the second part of Advent of Code 2026 day 01.
func Part2(input string) {
	fmt.Println("Solution for part 2:")
	fmt.Println("🚧 unimplemented")
}
