package main

import "testing"

func TestPart1(t *testing.T) {
	// 4--9--2
	// |  |  |
	// 1--6--5
	// |  |  |
	// 3--8--7
	expected := "6"

	connections, groups := getAllConnections("test.txt")
	result := Part1(connections, groups)

	if result != expected {
		t.Errorf("Part1() = %s, want %s", result, expected)
	}
}

func TestPart2(t *testing.T) {
	t.Skip("Add example input and expected result")
}
