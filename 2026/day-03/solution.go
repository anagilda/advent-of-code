// Package main provides the solutions for Advent of Code 2026 day 03.
package main

import (
	"fmt"
	"os"
	"strings"
)

const tree = "#"
const ground = "."

func main() {
	fmt.Println("--- Day 3: Foggy Forest ---")
	fmt.Println()

	input, error := os.ReadFile("input.txt")
	if error != nil {
		panic(error)
	}

	Part1(string(input))
	Part2(string(input))
}

// Part1 solves the first part of Advent of Code 2026 day 03.
func Part1(input string) int {
	fmt.Println("Solution for part 1:")
	
	// list of lists of strings, each representing a row in the forest
	forestGrid := parseInput(input)
	// fmt.Println(forestGrid)


	squareCounter := 0
	lenRow := len(forestGrid)
	lenColumn := len(forestGrid[0])

	// Go through the coordinates of the trees in the forest that can be a top left corner of a square
	for row := 0; row < lenRow - 1; row++ {
		for column := 0; column < lenColumn - 1; column++ {
			if forestGrid[row][column] == tree {
				for index :=1; index < lenColumn - column && index < lenRow - row; index++ {
					if (isSquareCornerSet(forestGrid, row, column, index)) {
						squareCounter++
						// fmt.Println("🟪: ", row, column, "( size:", index + 1, ")")
					}
				}
			}
		}
	}

	// while not end of row or column, move by 1, and check square possibility

	fmt.Println("⭐️", squareCounter)
	return squareCounter
}

// Part2 solves the second part of Advent of Code 2026 day 03.
func Part2(input string) int {
	fmt.Println("Solution for part 2:")
	fmt.Println("🚧 unimplemented")
	return 0
}

func parseInput(input string) [][]string {
	var grid [][]string

	for _, line := range strings.Split(strings.TrimSpace(input), "\n") {
		row := strings.Split(line, "")
		grid = append(grid, row)
	}

	return grid
}

func isSquareCornerSet(grid [][]string, row, column, size int) bool {
	return grid[row][column+size] == tree &&
		grid[row+size][column] == tree &&
		grid[row+size][column+size] == tree
}
