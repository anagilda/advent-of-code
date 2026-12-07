// Package main provides the solutions for Advent of Code 2026 day 07.
package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Coordinate struct {
    X int
    Y int
}
func (c Coordinate) Add(vector Coordinate) Coordinate {
	return Coordinate{
		X: c.X + vector.X,
		Y: c.Y + vector.Y,
	}
}

type LocationType int

const (
	LocationTypeAbsolute LocationType = iota
	LocationTypeVector
	LocationTypeBetween
)

type Location struct {
	Type       LocationType
	Coordinate Coordinate
	Resolved   bool

	// LocationTypeVector
	Vector  *Coordinate
	From    string

	// LocationTypeBetween
	Between [2]string
}

func main() {
	fmt.Println("--- Day 7: Lava Flows ---")
	fmt.Println()

	input, error := os.ReadFile("input.txt")
	if error != nil {
		panic(error)
	}

	Part1(string(input))
	Part2(string(input))
}

// Part1 solves the first part of Advent of Code 2026 day 07.
func Part1(input string) Coordinate {
	fmt.Println("Solution for part 1:")

	locations := parseLocations(input)
	
	shovel := locations["SHOVEL"].GetCoordinate(locations)
	fmt.Printf("⭐️ %d,%d\n", shovel.X, shovel.Y)

	return shovel
}

// Part2 solves the second part of Advent of Code 2026 day 07.
func Part2(input string) {
	fmt.Println("Solution for part 2:")
	fmt.Println("🚧 unimplemented")
}

func parseLocations(input string) map[string]*Location {
	locations := make(map[string]*Location)

	for _, line := range strings.Split(strings.TrimSpace(input), "\n") {
		parts := strings.SplitN(line, " is ", 2)
		if len(parts) != 2 {
			continue
		}

		locationName := parts[0]
		instruction := parts[1]

		location := Location{Resolved: false}

		switch {
		case strings.HasPrefix(instruction, "at "):
			location.Type = LocationTypeAbsolute

			coordinates := strings.TrimPrefix(instruction, "at ")
			location.Coordinate = parseCoordinates(coordinates)
			location.Resolved = true
			// fmt.Println("⚪️:", locationName, location)

		case strings.HasPrefix(instruction, "+"),
			strings.HasPrefix(instruction, "-"):
			location.Type = LocationTypeVector

			parts := strings.SplitN(instruction, " from ", 2)

			vector := parseCoordinates(parts[0])
			location.Vector = &vector
			location.From = parts[1]

			// fmt.Println("🟡:", locationName, location)

		case strings.HasPrefix(instruction, "between "):
			location.Type = LocationTypeBetween

			betweenPoints := strings.TrimPrefix(instruction, "between ")
			parts := strings.SplitN(betweenPoints, " and ", 2)
			location.Between = [2]string{parts[0], parts[1]}

			// fmt.Println("🟠:", locationName, location)
		}

		locations[locationName] = &location
	}

	return locations
}


func (location *Location) resolve(locations map[string]*Location) {

	if location.Resolved {
		return
	}

	switch location.Type {
	case LocationTypeVector:
		location.resolveFromVector(locations)
		location.Resolved = true

	case LocationTypeBetween:
		location.resolveFromBetween(locations)
		location.Resolved = true

	} 

}

func (location *Location) resolveFromVector(locations map[string]*Location) {
	from := locations[location.From]
	fromCoordinate := from.GetCoordinate(locations)

	location.Coordinate = fromCoordinate.Add(*location.Vector)
	location.Resolved = true
}

func (location *Location) resolveFromBetween(locations map[string]*Location) {
	from, to := locations[location.Between[0]], locations[location.Between[1]]
	fromCoordinate := from.GetCoordinate(locations)
	toCoordinate := to.GetCoordinate(locations)

	location.Coordinate = Coordinate{
		X: (fromCoordinate.X + toCoordinate.X) / 2,
		Y: (fromCoordinate.Y + toCoordinate.Y) / 2,
	}
	location.Resolved = true
}

func (location *Location) GetCoordinate(locations map[string]*Location) Coordinate {
	if !location.Resolved {
		location.resolve(locations)
	}

	return location.Coordinate
}

func parseCoordinates(input string) Coordinate {
	parts := strings.Split(input, ",")

	x, _ := strconv.Atoi(parts[0])
	y, _ := strconv.Atoi(parts[1])

	return Coordinate{X: x, Y: y}
}