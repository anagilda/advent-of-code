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

	data, err := os.ReadFile("input.txt")
	if err != nil {
		panic(err)
	}

	input := strings.TrimSpace(string(data))

	Part1(input)
	Part2(input)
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
func Part2(robotInstructions string) int {
	fmt.Println("Solution for part 2:")

	counts := make(map[rune]int)
	for _, char := range robotInstructions {
		counts[char]++
	}

	var builder strings.Builder
	builder.WriteRune('r')
	counts[rune('r')]--

	current_position := 0

	// Find new order
	for i := 1; i <= len(robotInstructions); i++ {
		max_distance := len(path)

		for builder.Len() < i && max_distance > 0 {
			target_position := (current_position + max_distance) % len(path)
			if counts[rune(path[target_position])] > 0{
				builder.WriteRune(rune(path[target_position]))
				counts[rune(path[target_position])]--

				current_position = target_position
			} else {
				max_distance--
			}
		}
	}
	newInstructions := builder.String()
	// fmt.Println("New Instructions: ", newInstructions)

	distance := 0
	current_position = 0

	// Count distance traveled for each instruction
	for _, instruction := range newInstructions {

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
