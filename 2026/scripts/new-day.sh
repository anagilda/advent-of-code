#!/usr/bin/env bash

set -euo pipefail

# Validate arguments.
if [[ $# -ne 1 ]]; then
    echo "Usage: make new-day DAY=1"
    exit 1
fi

DAY="$1"

if ! [[ "$DAY" =~ ^[0-9]+$ ]] || (( DAY < 1 || DAY > 12 )); then
    echo "DAY must be a number between 1 and 12"
    exit 1
fi

# Define directory and package names.
DAY_PADDED=$(printf "%02d" "$DAY")
DAY_DIR="day-${DAY_PADDED}"
PACKAGE_NAME="main"

# Avoid overwriting existing solutions.
if [[ -d "$DAY_DIR" ]]; then
    echo "$DAY_DIR already exists"
    exit 1
fi

echo "Creating $DAY_DIR..."

mkdir -p "$DAY_DIR"

# Generate implementation.
cat > "$DAY_DIR/solution.go" <<EOF
// Package ${PACKAGE_NAME} provides the solutions for Advent of Code 2026 day ${DAY_PADDED}.
package ${PACKAGE_NAME}

import (
	"fmt"
	"os"
)

func main() {
    fmt.Println("--- Day ${DAY} ---")
    fmt.Println()

	input, error := os.ReadFile("input.txt")
	if error != nil {
		panic(error)
	}

    Part1(string(input))
	Part2(string(input))
}

// Part1 solves the first part of Advent of Code 2026 day ${DAY_PADDED}.
func Part1(input string) {
    fmt.Println("Solution for part 1:")
    fmt.Println("🚧 unimplemented")
}

// Part2 solves the second part of Advent of Code 2026 day ${DAY_PADDED}.
func Part2(input string) {
    fmt.Println("Solution for part 2:")
    fmt.Println("🚧 unimplemented")
}
EOF

# Generate tests.
cat > "$DAY_DIR/solution_test.go" <<EOF
package ${PACKAGE_NAME}

import "testing"

func TestPart1(t *testing.T) {
    t.Skip("Add example input and expected result")
}

func TestPart2(t *testing.T) {
    t.Skip("Add example input and expected result")
}
EOF

# Create puzzle input file.
touch "$DAY_DIR/input.txt"

# Format Go files.
gofmt -w "$DAY_DIR"

echo "Successfully created $DAY_DIR"
echo "  - solution.go"
echo "  - solution_test.go"
echo "  - input.txt"
