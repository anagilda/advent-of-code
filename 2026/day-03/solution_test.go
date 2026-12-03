package main

import "testing"

func TestPart1(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected int
	}{
		{
			name: "one square - 1",
			input: `#...#
.....
.....
.....
#...#`,
			expected: 1,
		},
		{
			name: "one square - 2",
			input: `.#..#
.....
.....
.#..#
.....`,
			expected: 1,
		},
		{
			name: "one square - 3",
			input: `.....
.....
.##..
.##..
.....`,
			expected: 1,
		},
		{
			name: "one square - 4",
			input: `#.###
.##.#
##.##
.#.#.
.##.#`,
			expected: 1,
		},
		{
			name: "two squares - 1",
			input: `#..#
.##.
.##.
#..#`,
			expected: 2,
		},
		{
			name: "two squares - 2",
			input: `#...#
.....
..#.#
.....
#.#.#`,
			expected: 2,
		},
		{
			name: "two squares - 3",
			input: `#...#..
.......
..#...#
.......
#...#..
.......
..#...#`,
			expected: 2,
		},
		{
			name: "two squares - 4",
			input: `.##..
.##.#
.....
#.##.
..##.`,
			expected: 2,
		},
		{
			name: "five squares",
			input: `#.#.#
.....
#.#.#
.....
#.#.#`,
			expected: 5,
		},
		{
			name: "thirty squares",
			input: `#####
#####
#####
#####
#####`,
			expected: 30,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Part1(tt.input)

			if got != tt.expected {
				t.Errorf("Part1() = %d, want %d", got, tt.expected)
			}
		})
	}
}

func TestPart2(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected int
	}{
		{
			name: "one square - 1",
			input: `#...#
.....
.....
.....
#...#`,
			expected: 1,
		},
		{
			name: "one square - 2",
			input: `.#...
....#
.....
#....
...#.`,
			expected: 1,
		},
		{
			name: "one square - 3",
			input: `..#..
.....
#...#
.....
..#..`,
			expected: 1,
		},
		{
			name: "one square - 4",
			input: `....#..
.......
#......
.......
......#
.......
..#....`,
			expected: 1,
		},
		{
			name: "six squares - 1",
			input: `#..#..#
.......
.......
#..#..#
.......
.......
#..#..#`,
			expected: 6,
		},
		{
			name: "six squares - 2",
			input: `..#....
....#..
.#....#
...#...
#....#.
..#....
....#..`,
			expected: 6,
		},
		{
			name: "five squares",
			input: `#.###
.##.#
##.##
.#.#.
.##.#`,
			expected: 5,
		},
		{
			name: "196 squares",
			input: `#######
#######
#######
#######
#######
#######
#######`,
			expected: 196,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Part2(tt.input)

			if got != tt.expected {
				t.Errorf("Part2() = %d, want %d", got, tt.expected)
			}
		})
	}
}
