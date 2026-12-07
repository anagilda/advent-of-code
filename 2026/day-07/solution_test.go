package main

import "testing"

func TestPart1(t *testing.T) {
	input := `A is at 10606,13707
B is +17,-161 from A
C is -91,+60 from D
E is at 10379,13888
G is +0,-0 from H
SHOVEL is between F and C
F is at 9960,13817
D is between E and B`

	expected := Coordinate{
		X: 10185,
		Y: 13797,
	}

	locations := parseLocations(input)
	got := Part1(locations)

	if got != expected {
		t.Errorf("Part1() = %v, want %v", got, expected)
	}
}

func TestPart2(t *testing.T) {
	t.Skip("Nothing new to test!")
}
