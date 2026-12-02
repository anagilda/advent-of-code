// Package main provides the solutions for Advent of Code 2026 day 02.
package main

import (
	"fmt"
	"os"
	"strings"
)

const path = "roygbv"

func main() {
	fmt.Println("--- Day 2: Fulminating Farmlan ---")
	fmt.Println()

	input, error := os.ReadFile("input.txt")
	if error != nil {
		panic(error)
	}

	Part1(string(input))
	Part2(string(input))
}

// Part1 solves the first part of Advent of Code 2026 day 02.
func Part1(robotInstructions string) int {
	fmt.Println("Solution for part 1:")

	distance := 0
	current_position := 0

	for _, instruction := range robotInstructions {

		target_position := strings.Index(path, string(instruction))
		if target_position == -1 {
			// fmt.Println("Invalid instruction: ", string(instruction))
			continue
		}

		if (target_position > current_position) {
			distance += target_position - current_position
		} else {
			distance += len(path) - current_position + target_position
		}

		// fmt.Printf("Instruction: %s, Current Position: %d, Target Position: %d, Distance Travelled: %d\n", string(instruction), current_position, target_position, distance)
		current_position = target_position
	}
	
	fmt.Println("⭐️", distance)
	return distance
}

// Part2 solves the second part of Advent of Code 2026 day 02.
func Part2(input string) {
	fmt.Println("Solution for part 2:")
	fmt.Println("🚧 unimplemented")
}
