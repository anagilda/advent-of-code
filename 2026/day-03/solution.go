// Package main provides the solutions for Advent of Code 2026 day 03.
package main

import (
	"fmt"
	"os"
	"sort"
	"strings"
)

const TREE = "#"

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
			if forestGrid[row][column] != TREE {
				continue
			}

			for index :=1; index < lenColumn - column && index < lenRow - row; index++ {
				if (isSquareCornerSet(forestGrid, row, column, index)) {
					squareCounter++
					// fmt.Println("🟪: ", row, column, "( size:", index + 1, ")")
				}
			}
		}
	}

	fmt.Println("⭐️", squareCounter)
	return squareCounter
}

func Part2(input string) int {
	fmt.Println("Solution for part 2:")
	
	// list of lists of strings, each representing a row in the forest
	forestGrid := parseInput(input)

	squares := make(map[string]bool)
	lenRow := len(forestGrid)
	lenColumn := len(forestGrid[0])

	// Go through the coordinates of the trees in the forest that can be a top left corner of a square
	for row := 0; row < lenRow - 1; row++ {
		for column := 0; column < lenColumn - 1; column++ {
			if forestGrid[row][column] != TREE {
				continue
			}
			
			for rowOffset := -(lenRow - 1); rowOffset <= lenRow-1; rowOffset++ {
				for columnOffset := -(lenColumn - 1); columnOffset <= lenColumn-1; columnOffset++ {
					if rowOffset == 0 && columnOffset == 0 {
						continue
					}

					if isSquareCornerSetWithRotation(
						forestGrid, row, column, rowOffset, columnOffset,
					) {
						corners := getSquareCorners(row, column, rowOffset, columnOffset)
						key := squareKey(corners)
						squares[key] = true
					}

				}
			}
		}
	}

	fmt.Println("⭐️", len(squares))
	return len(squares)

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
    return grid[row][column+size] == TREE &&
		grid[row+size][column] == TREE &&
		grid[row+size][column+size] == TREE
}

func getSquareCorners(
    row int,
    column int,
    rowOffset int,
    columnOffset int,
) [][2]int {
    topLeft := [2]int{row, column}

    topRight := [2]int{
        row + rowOffset,
        column + columnOffset,
    }

    bottomLeft := [2]int{
        row - columnOffset,
        column + rowOffset,
    }

    bottomRight := [2]int{
        row + rowOffset - columnOffset,
        column + columnOffset + rowOffset,
    }

    return [][2]int{
        topLeft,
        topRight,
        bottomLeft,
        bottomRight,
    }
}

func squareKey(corners [][2]int) string {
    sort.Slice(corners, func(i, j int) bool {
        if corners[i][0] == corners[j][0] {
            return corners[i][1] < corners[j][1]
        }
        return corners[i][0] < corners[j][0]
    })

    return fmt.Sprint(corners)
}

func isSquareCornerSetWithRotation(
    forestGrid [][]string,
    row int,
    column int,
    rowOffset int,
    columnOffset int,
) bool {
    corners := getSquareCorners(row, column, rowOffset, columnOffset)

    for _, corner := range corners {
        cornerRow := corner[0]
        cornerColumn := corner[1]

        if cornerRow < 0 || cornerRow >= len(forestGrid) {
            return false
        }
        if cornerColumn < 0 || cornerColumn >= len(forestGrid[cornerRow]) {
            return false
        }

        if forestGrid[cornerRow][cornerColumn] != TREE {
            return false
        }
    }

    return true
}