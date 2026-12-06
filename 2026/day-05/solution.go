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

	allPossibleResults := getAllPossibleResults(buttons, 3, 0)

	sum := sumPossibleResults(allPossibleResults)
	fmt.Println("⭐️", sum)
	return sum
}

// Part2 solves the second part of Advent of Code 2026 day 05.
func Part2(input string) int {
	fmt.Println("Solution for part 2:")
	buttons := getButtons(input)

	allPossibleResults := getAllPossibleResults(buttons, 0, 4)

	sum := sumPossibleResults(allPossibleResults)
	fmt.Println("⭐️", sum)
	return sum
	
}

func getButtons(input string) []string {
	buttons := strings.Split(
		strings.TrimSpace(
			strings.ReplaceAll(input[1:], "]", ""),
		), " [",
	)

	return buttons

}

func calculateFancyMicrowaveDisplay(combination []string, current int) int {
	result := 0 + current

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

func getAllPossibleResults(buttons []string, presses int, maxDisplay int) map[int]bool {
	visitedDisplays := map[int]bool{}

	var generate func([]string, int)

	generate = func(current []string, currentDisplay int) {
		lastButton := []string{}
		if len(current) > 0 {
			lastButton = current[len(current)-1:]
		}

		result := calculateFancyMicrowaveDisplay(lastButton, currentDisplay)

		if maxDisplay > 0 {
			if len(strconv.Itoa(result)) > maxDisplay {
				return
			}

			if visitedDisplays[result] {
				return
			}
		}

		visitedDisplays[result] = true

		if presses > 0 && len(current) == presses {
			return
		}

		for _, button := range buttons {
			generate(append(current, button), result)
		}
	}

	generate(nil, 0)

	return visitedDisplays
}

func sumPossibleResults(results map[int]bool) int {
	sum := 0

	for result := range results {
		sum += result
	}

	return sum
}