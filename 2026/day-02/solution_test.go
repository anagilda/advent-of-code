package main

import "testing"

func TestPart1(t *testing.T) {
	tests := []struct {
		input    string
		expected int
	}{
		{"roygbv", 11},
		{"vbgyor", 30},
		{"vvvvvv", 35},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got := Part1(tt.input)

			if got != tt.expected {
				t.Errorf("Part1(%q) = %d, want %d", tt.input, got, tt.expected)
			}
		})
	}
}

func TestPart2(t *testing.T) {
	t.Skip("Add example input and expected result")
}
