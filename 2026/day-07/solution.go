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
	LocationTypeUnknownEdge
)

type UnknownEdgeConstraint struct {
    OppositeEdge string
    Middle       string
}

type Location struct {
	Type       LocationType
	Coordinate Coordinate
	Resolved   bool

	// LocationTypeVector
	Vector  *Coordinate
	From    string

	// LocationTypeBetween
	Between [2]string
	HasBetween bool

	// LocationTypeUnknownEdge
	Constraints []UnknownEdgeConstraint
}

func main() {
	fmt.Println("--- Day 7: Lava Flows ---")
	fmt.Println()

	input, error := os.ReadFile("input.txt")
	if error != nil {
		panic(error)
	}
	locations := parseLocations(string(input))

	Part1(locations)
	Part2(locations)
}

// Part1 solves the first part of Advent of Code 2026 day 07.
func Part1(locations map[string]*Location) Coordinate {
	fmt.Println("Solution for part 1:")

	shovel := locations["SHOVEL"].GetCoordinate(locations)
	fmt.Printf("⭐️ %d,%d\n", shovel.X, shovel.Y)

	return shovel
}

// Part2 solves the second part of Advent of Code 2026 day 07.
func Part2(locations map[string]*Location) Coordinate {
	fmt.Println("Solution for part 2:")
	
	quantumUncertainty := locations["X"].GetCoordinate(locations)
	fmt.Printf("⭐️ %d,%d\n", quantumUncertainty.X, quantumUncertainty.Y)

	return quantumUncertainty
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
			location.HasBetween = true
			location.Type = LocationTypeBetween

			betweenPoints := strings.TrimPrefix(instruction, "between ")
			parts := strings.SplitN(betweenPoints, " and ", 2)
			location.Between = [2]string{parts[0], parts[1]}

			// WR is between C and X
			// THHPP is between QHQV and C
			for _, point := range parts {
				oppositeEdge := parts[0]
				if point == parts[0] {
					oppositeEdge = parts[1]
				}

				location, exists := locations[point]

				if !exists {
					location = &Location{
						Type: LocationTypeUnknownEdge,
					}
					locations[point] = location
				}

				if location.Type == LocationTypeUnknownEdge {
					location.Constraints = append(
						location.Constraints,
						UnknownEdgeConstraint{
							OppositeEdge: oppositeEdge,
							Middle:       locationName,
						},
					)
				}

				fmt.Println("❗️:", point, locations[point])

			}

			fmt.Println("🟠:", locationName, location)
		}

		if existing, exists := locations[locationName]; exists {
			if location.HasBetween {
				existing.Between = location.Between
				existing.HasBetween = true

				// Preserve an existing absolute coordinate.
				if existing.Resolved {
					continue
				}
			}

			*existing = location
		} else {
			locations[locationName] = &location
		}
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

	case LocationTypeBetween:
		location.resolveFromBetween(locations)

	case LocationTypeUnknownEdge:
		ok := location.resolveFromUnknownEdge(locations)
		if !ok {
			fmt.Println("🟪", location)
			panic("cannot resolve unknown edge: dependencies not resolved")
		}
	} 

}

func (location *Location) resolveFromVector(locations map[string]*Location) {
	from := locations[location.From]
	fromCoordinate := from.GetCoordinate(locations)

	location.Coordinate = fromCoordinate.Add(*location.Vector)
	location.Resolved = true
}

func (location *Location) resolveFromBetween(
    locations map[string]*Location,
) {
    for _, alias := range location.findAliases(locations) {
        if alias.Resolved {
            location.Coordinate = alias.Coordinate
            location.Resolved = true
            return
        }
    }

    from, to := locations[location.Between[0]], locations[location.Between[1]]

    fromCoordinate := from.GetCoordinate(locations)
    toCoordinate := to.GetCoordinate(locations)

    location.Coordinate = Coordinate{
        X: (fromCoordinate.X + toCoordinate.X) / 2,
        Y: (fromCoordinate.Y + toCoordinate.Y) / 2,
    }

    location.Resolved = true
}

func (location *Location) resolveFromUnknownEdge(locations map[string]*Location) bool {
    for _, constraint := range location.Constraints {
        opposite := locations[constraint.OppositeEdge]
        middle := locations[constraint.Middle]

        if opposite == nil || middle == nil {
            continue
        }

        if !opposite.Resolved || !middle.Resolved {
            continue
        }

        oppositeCoordinate := opposite.Coordinate
        middleCoordinate := middle.Coordinate

        location.Coordinate = Coordinate{
            X: 2*middleCoordinate.X - oppositeCoordinate.X,
            Y: 2*middleCoordinate.Y - oppositeCoordinate.Y,
        }

        location.Resolved = true
        return true
    }

    return false
}

func (location *Location) GetCoordinate(locations map[string]*Location) Coordinate {
	if !location.Resolved {
		fmt.Printf("Resolving: %+v\n", location)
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

func (location *Location) findAliases(
    locations map[string]*Location,
) []*Location {
    if !location.HasBetween {
        return nil
    }

    aliases := []*Location{}

    for _, candidate := range locations {
        if candidate == location || !candidate.HasBetween {
            continue
        }

        sameOrder := candidate.Between == location.Between

        reverseOrder := candidate.Between[0] == location.Between[1] &&
            candidate.Between[1] == location.Between[0]

        if sameOrder || reverseOrder {
            aliases = append(aliases, candidate)
        }
    }

    return aliases
}
