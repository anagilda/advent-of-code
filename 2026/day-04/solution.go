// Package main provides the solutions for Advent of Code 2026 day 04.
package main

import (
	"fmt"
	"os"
	"strings"
)

type Color byte

const (
	Unknown Color = '?'

	Red    Color = 'r'
	Orange Color = 'o'
	Yellow Color = 'y'
	Green  Color = 'g'
	Blue   Color = 'b'
	Violet Color = 'v'
)

var AllColors = []Color{
	Red, Orange, Yellow, Green, Blue, Violet,
}


func main() {
	fmt.Println("--- Day 4: Perilous Pier ---")
	fmt.Println()

	input, error := os.ReadFile("input.txt")
	if error != nil {
		panic(error)
	}

	Part1(string(input))
	Part2(string(input))
}

// Part1 solves the first part of Advent of Code 2026 day 04.
func Part1(input string) int {
	fmt.Println("Solution for part 1:")

	totalInstructions := 0
	
	barcodes := parseInput(input)
	
	for _, barcode := range barcodes {
		instructions := findShortestSequenceOfInstructions(barcode)
		totalInstructions += len(instructions)
	}
	
	fmt.Println("⭐️", totalInstructions)
	
	return totalInstructions
}

// Part2 solves the second part of Advent of Code 2026 day 04.
func Part2(input string) int {
	fmt.Println("Solution for part 2:")

	barcode := removeNewLines(input)
	instructions := findShortestSequenceOfInstructions(barcode)
	
	fmt.Println("⭐️", len(instructions))
	return len(instructions)
}

func parseInput(input string) []string {
    lines := strings.Split(strings.TrimSpace(input), "\n")
    return lines
}

func findShortestSequenceOfInstructions(instructions string) []byte {
	// fmt.Println("⚪️", instructions)

	targetLength := len(instructions)
	sequence := []byte{}

	for length :=1; length <= targetLength; length++ {
		// fmt.Println("-- Pattern with length:", length)
		newInstructions := []byte(strings.Clone(instructions))

		sequence = []byte{}
		for index := 0; index < length; index++ {
			if newInstructions[index] == byte(Unknown) {

				substitution := Unknown
				for multiplier := 1; index + multiplier*length < targetLength; multiplier++ {
					nextIndex := index + multiplier*length

					if newInstructions[nextIndex] != byte(Unknown) {
						substitution = Color(newInstructions[nextIndex])

						// fmt.Println("🔄 Substituting ? with ", string(byte(substitution)))
						break
					}
				}
				if substitution == Unknown {
					// pick random color from AllColors
					randomColor := Red
					substitution = randomColor
					// fmt.Println("🔄 Substituting ? with random color", string(byte(substitution)))

				}

				sequence = append(sequence, byte(substitution))

			} else {
				sequence = append(sequence, newInstructions[index])
			}

		}

		pattern := string(sequence)
		repetitions := (targetLength + len(pattern) - 1) / len(pattern)

		result := strings.Repeat(pattern, repetitions)
		result = result[:targetLength]

		if matchesInstructions(pattern, instructions) {
			// fmt.Println("✅", result)
			return sequence
		}
		// } else {
		// 	fmt.Println("❌", pattern, "-->", result, "does not match", string(newInstructions))
		// }
	}

	fmt.Println("❌ No valid sequence found")
	return nil
}

func matchesInstructions(sequence, instructions string) bool {
	for index := range instructions {
		sequenceIndex := index % len(sequence)

		if instructions[index] != byte(Unknown) &&
			instructions[index] != sequence[sequenceIndex] {
			return false
		}
	}

	return true
}

func removeNewLines(input string) string {
	return strings.ReplaceAll(input, "\n", "")
}
