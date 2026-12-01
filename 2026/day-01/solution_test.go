package main

import (
	"testing"
)

func TestPart1(t *testing.T) {
	input := `57
57
55
57
76
78
57
45
43
78
43
76
43
78
57
45
57
76
43
43
76`

	expected := 186276
	got := Part1(input)

	if got != expected {
        t.Errorf("Part1() = %d, want %d", got, expected)
    }

}

func TestPart2(t *testing.T) {
	input := `57
57
55
57
76
78
57
45
43
78
43
76
43
78
57
45
57
76
43
43
76`

	expected := 193050
	got := Part2(input)

	if got != expected {
        t.Errorf("Part2() = %d, want %d", got, expected)
    }

}
