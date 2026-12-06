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
	grid := createGrid(connections, groups)
	result := Part1(grid)

	if result != expected {
		t.Errorf("Part1() = %s, want %s", result, expected)
	}
}

func TestPart2(t *testing.T) {
	expected := Coordinate{X:12, Y:22}

	connections, groups := getAllConnections("test.txt")
	grid := createGrid(connections, groups)
	knownLights := map[string]Coordinate{
		"1": Coordinate{X:11, Y:20},
		"2": Coordinate{X:10, Y:22},
		"3": Coordinate{X:12, Y:20},
	}
	result := Part2(grid, "7", knownLights)

	if result != expected {
		t.Errorf("Part2() = %+v, want %+v", result, expected)
	}
}
