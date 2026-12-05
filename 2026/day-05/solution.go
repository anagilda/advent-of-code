// Package main provides the solutions for Advent of Code 2026 day 05.
package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	fmt.Println("--- Day 5: Rhythmic Factory ---")
	fmt.Println()

	input, error := os.ReadFile("input.txt")
	if error != nil {
		panic(error)
	}

	Part1(string(input))
	Part2(string(input))
}

// Part1 solves the first part of Advent of Code 2026 day 05.
func Part1(input string) int {
	fmt.Println("Solution for part 1:")

	buttons := getButtons(input)
	// fmt.Println("🟣", buttons)

	allPossibleResults := getAllPossibleResults(buttons, 3)

	// fmt.Println(allPossibleResults)

	sum := 0
	for result := range allPossibleResults {
		sum += result
	}

	fmt.Println("⭐️", sum)
	return  sum
}

// Part2 solves the second part of Advent of Code 2026 day 05.
func Part2(input string) {
	fmt.Println("Solution for part 2:")
	fmt.Println("🚧 unimplemented")
}

func getButtons(input string) []string {
	buttons := strings.Split(
		strings.TrimSpace(
			strings.ReplaceAll(input[1:], "]", ""),
		), " [",
	)

	return buttons

}

func getButtonCombinations(buttons []string, maxSize int) map[string][]string {
	results := make(map[string][]string)
	// TODO: do not store the combinations themselves, only the calculation result

	var generate func([]string)

	generate = func(current []string) {
		key := strings.Join(current, ",")

		results[key] = append([]string{}, current...)

		if len(current) == maxSize {
			return
		}

		for _, button := range buttons {
			generate(append(current, button))
		}
	}

	generate(nil)

	return results
}

func calculateFancyMicrowaveDisplay(combination []string) int {
	result := 0

	for _, button := range combination {
		switch {
		case len(button) == 1 && button[0] >= '0' && button[0] <= '9':
			resultString := strconv.Itoa(result)
			result, _ = strconv.Atoi(resultString + button)
		case button[0] == '*':
			multiplier, _ := strconv.Atoi(button[1:])
			result *= multiplier
		case button[0] == '/':
			divider, _ := strconv.Atoi(button[1:])
			result /= divider
		case len(button) >= 3 && button[1] == '-' && button[2] == '>':
			resultString := strconv.Itoa(result)
			result, _ = strconv.Atoi(strings.ReplaceAll(resultString, string(button[0]), string(button[3])))
		case button == "oct":
			octal := strconv.FormatInt(int64(result), 8)
			result, _ = strconv.Atoi(octal)
		case button == "bksp":
			if result != 0 {
				// fmt.Println("before bksp", result)
				resultString := strconv.Itoa(result)
				result, _ = strconv.Atoi(resultString[:len(resultString)-1])
				// fmt.Println("after bksp", result)
			}
		}
	}

	return result
}

func getAllPossibleResults(buttons []string, presses int) map[int]bool {

	buttonCombinations := getButtonCombinations(buttons, presses)
	// fmt.Println(buttonCombinations)

	possibleResults := map[int]bool{}
	for _, combination := range buttonCombinations {
		possibleResults[calculateFancyMicrowaveDisplay(combination)] = true
	}

	return possibleResults
}