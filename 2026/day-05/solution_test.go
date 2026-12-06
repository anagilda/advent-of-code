package main

import "testing"

func TestCalculateFancyMicrowaveDisplay(t *testing.T) {
	tests := []struct {
		name     string
		buttons  []string
		expected int
	}{
		{
			name:     "multiplication",
			buttons:  []string{"7", "*2", "*10"},
			expected: 140,
		},
		{
			name:     "division",
			buttons:  []string{"1", "0", "0", "0", "/2", "/4"},
			expected: 125,
		},
		{
			name:     "replacement",
			buttons:  []string{"9", "8", "3", "6", "3->7", "3->7"},
			expected: 9876,
		},
		{
			name:     "digits, bksp and oct",
			buttons:  []string{"1", "2", "3", "5", "bksp", "oct", "oct"},
			expected: 255,
		},

		{
			name:     "...",
			buttons:  []string{"9", "*9", "9"},
			expected: 819,
		},
		
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := calculateFancyMicrowaveDisplay(tt.buttons, 0)

			if got != tt.expected {
				t.Errorf("calculateFancyMicrowaveDisplay() = %d, want %d", got, tt.expected)
			}
		})
	}
}

func TestGetAllPossibleResults(t *testing.T) {
	input := []string{
		"9", "*9", "/2", "1->9", "oct", "bksp",
	}

	expected := map[int]bool{
		0:   true,
		1:   true,
		2:   true,
		4:   true,
		5:   true,
		8:   true,
		9:   true,
		11:  true,
		13:  true,
		36:  true,
		40:  true,
		49:  true,
		81:  true,
		89:  true,
		99:  true,
		119: true,
		121: true,
		143: true,
		729: true,
		819: true,
		891: true,
		999: true,
	}

	got := getAllPossibleResults(input, 3, 0)

	for result := range got {
		if !expected[result] {
			t.Errorf("unexpected result: %d", result)
		}
	}

	for result := range expected {
		if !got[result] {
			t.Errorf("missing expected result: %d", result)
		}
	}
}

func TestPart1(t *testing.T) {
	input := `[9] [*9] [/2] [1->9] [oct] [bksp]`
	expected := 4268

	got := Part1(input)

	if got != expected {
		t.Errorf("Part1() = %d, want %d", got, expected)
	}
}

func TestPart2(t *testing.T) {
	input := `[9] [*9] [/2] [1->9] [oct] [bksp]`
	expected := 35332647

	got := Part2(input)

	if got != expected {
		t.Errorf("Part2() = %d, want %d", got, expected)
	}
}
