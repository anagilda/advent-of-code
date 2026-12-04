package main

import "testing"

func TestFindShortestSequenceOfInstructions(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected int
	}{
		{
			name:     "first line",
			input:    "rgbrgbrgbr",
			expected: 3,
		},
		{
			name:     "second line",
			input:    "?rv",
			expected: 2,
		},
		{
			name:     "third line",
			input:    "o??v???y",
			expected: 5,
		},
		{
			name:     "fourth line",
			input:    "??bg?v??",
			expected: 4,
		},
		{
			name:     "fifth line",
			input:    "??b?????",
			expected: 1,
		},
		{
			name:     "sixth line",
			input:    "???",
			expected: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := findShortestSequenceOfInstructions(tt.input)

			if len(got) != tt.expected {
				t.Errorf(
					"findShortestSequenceOfInstructions(%q) returned %d instructions, want %d",
					tt.input,
					len(got),
					tt.expected,
				)
			}
		})
	}
}

func TestPart1(t *testing.T) {
	input := `rgbrgbrgbr
?rv
o??v???y
??bg?v??
??b?????
???`

	expected := 16
	got := Part1(input)

	if got != expected {
		t.Errorf("Part1() = %d, want %d", got, expected)
	}
}

func TestPart2(t *testing.T) {
	input := `rro???g?g?????r???????g???yy?v?o???vb?g???y??v?or????r?o????????r??v?r`

	expected := 16
	got := Part2(input)

	if got != expected {
		t.Errorf("Part2() = %d, want %d", got, expected)
	}
}
