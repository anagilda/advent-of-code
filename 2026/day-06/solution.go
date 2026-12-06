// Package main provides the solutions for Advent of Code 2026 day 06.
package main

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"sort"
	"strconv"
	"strings"
)

type Set map[string]struct{}

func (set Set) Add(value string) {
	set[value] = struct{}{}
}
func (set Set) Remove(value string) {
	delete(set, value)
}

type Graph map[string]Set

type LightMap struct {
	Corners     Set
	OuterSquare Set
}

type Coordinate struct {
    X int
    Y int
}
type Grid map[Coordinate]string

func main() {
	fmt.Println("--- Day 6: Obscured Airfield ---")
	fmt.Println()

	pointConnections, lightMap := getAllConnections("input.txt")
	grid := createGrid(pointConnections, lightMap)

	Part1(grid)

	knownLights := map[string]Coordinate{
		"1": Coordinate{X:47, Y:30},
		"2": Coordinate{X:29, Y:59},
		"3": Coordinate{X:56, Y:35},
	}
	Part2(grid, "2026", knownLights)
}

// Part1 solves the first part of Advent of Code 2026 day 06.
func Part1(grid Grid) string {
	fmt.Println("Solution for part 1:")

	numberOfPoints := len(grid)
	squareSize := int(math.Sqrt(float64(numberOfPoints)))
	// fmt.Println("⬜️ size", squareSize)
	middleCoordinate := ((squareSize + 1) / 2) - 1
	// fmt.Println("⬜️ middle", middleCoordinate)

	// fmt.Println("🟪 grid:", grid)

	center := grid[Coordinate{X: middleCoordinate, Y: middleCoordinate}]

	fmt.Println("⭐️", center)

	return center
}

// Part2 solves the second part of Advent of Code 2026 day 06.
func Part2(grid Grid, pointId string, knownLights map[string]Coordinate) Coordinate {
	fmt.Println("Solution for part 2:")

	originalPoints := []Coordinate{}
	transformedPoints := []Coordinate{}

	var originalPointCoordinate Coordinate

	for coordinate, point := range grid {
		if point == pointId {
			originalPointCoordinate = coordinate
		}

		if transformedCoordinate, ok := knownLights[point]; ok {
			originalPoints = append(originalPoints, coordinate)
			transformedPoints = append(transformedPoints, transformedCoordinate)
		}
	}


	transform, ok := detectTransformation(originalPoints, transformedPoints)

	if !ok {
		panic("No valid transformation found")
	}

	newPoint := transform(originalPointCoordinate)
	
	fmt.Printf("⭐️ %d,%d\n", newPoint.X, newPoint.Y)
	return newPoint
}

func getAllConnections(fileName string) (Graph, LightMap) {
	file, err := os.Open(fileName)
	if err != nil {
		panic(err)
	}
	defer file.Close()

	pointConnections := make(Graph)
	groups := LightMap{
		Corners:     make(Set),
		OuterSquare: make(Set),
	}

	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())

		if line == "" {
			continue
		}

		parts := strings.SplitN(line, "-", 2)
		point := parts[0]
		connections := strings.Split(parts[1], ",")

		for _, connection := range connections {
			pointConnections.AddConnection(point, connection, &groups)
		}
	}

	if err := scanner.Err(); err != nil {
		panic(err)
	}

	return pointConnections, groups
}

func (graph Graph) AddConnection(from, to string, groups *LightMap) {
	if _, exists := graph[from]; !exists {
		graph[from] = make(Set)
	}

	if _, exists := graph[to]; !exists {
		graph[to] = make(Set)
	}

	graph[from].Add(to)
	graph[to].Add(from)

	groups.Update(from, len(graph[from]))
	groups.Update(to, len(graph[to]))
}

func (groups *LightMap) Update(point string, connections int) {
	groups.OuterSquare.Remove(point)
	groups.Corners.Remove(point)

	switch connections {
	case 3:
		groups.OuterSquare.Add(point)
	case 2:
		groups.Corners.Add(point)
	}
}

func firstKey(set Set) (string, bool) {
    for key := range set {
        return key, true
    }

    return "", false
}

func lowestKey(set Set) (string, bool) {
    var lowest string
    lowestValue := 0
    found := false

    for key := range set {
        value, err := strconv.Atoi(key)
        if err != nil {
            continue
        }

        if !found || value < lowestValue {
            lowest = key
            lowestValue = value
            found = true
        }
    }

    return lowest, found
}

func (lm *LightMap) getNextPointinFirstRow(
    previousPoint string,
    pointConnections Graph,
    lightsInMap Set,
) (string, bool) {
    for _, connection := range sortedKeys(pointConnections[previousPoint]) {
        _, isOuterSquare := lm.OuterSquare[connection]
        _, isCorner := lm.Corners[connection]
        _, existsInMap := lightsInMap[connection]

        if !existsInMap && (isOuterSquare || isCorner) {
            return connection, true
        }
    }

    return "", false
}

func (lm *LightMap) getNextRowFirstPoint(
    previousRowFirstPoint string,
    pointConnections Graph,
    lightsInMap Set,
    lightsSeen Set,
) (string, bool) {
    candidates := make(Set)

	for connection := range pointConnections[previousRowFirstPoint] {
        _, existsInMap := lightsInMap[connection]
        _, hasBeenSeen := lightsSeen[connection]

        if !existsInMap && hasBeenSeen {
            candidates.Add(connection)
        }
    }
	// fmt.Println("candidates:", candidates)
    return lowestKey(candidates)
}


func (lm *LightMap) getNextPoint(
    previousPoint string,
    pointConnections Graph,
    lightsInMap Set,
    lightsSeen Set,
) (string, bool) {
    candidates := make(Set)

    for connection := range pointConnections[previousPoint] {
        _, existsInMap := lightsInMap[connection]
        _, hasBeenSeen := lightsSeen[connection]

        if !existsInMap && hasBeenSeen {
            candidates.Add(connection)
        }
    }

	// fmt.Println("🪐 candidates:", candidates)
	// fmt.Println("🪐 previous:", previousPoint)
	// fmt.Println("🪐 connections:", pointConnections[previousPoint])
	// fmt.Println("🪐 map:", lightsInMap)
	// fmt.Println("🪐 seen:", lightsSeen)


    return lowestKey(candidates)
}

func sortedKeys(set Set) []string {
    keys := make([]string, 0, len(set))

    for key := range set {
        keys = append(keys, key)
    }

    sort.Slice(keys, func(i, j int) bool {
        a, _ := strconv.Atoi(keys[i])
        b, _ := strconv.Atoi(keys[j])
        return a < b
    })

    return keys
}

func createGrid(pointConnections Graph, lightMap LightMap) Grid {
	// fmt.Println(pointConnections)
	// fmt.Println("corners>", lightMap.Corners)

	numberOfPoints := len(pointConnections)
	squareSize := int(math.Sqrt(float64(numberOfPoints)))
	// fmt.Println("⬜️ size", squareSize)

	// build grid
	grid := make(Grid)

	cornerA, _ := lowestKey(lightMap.Corners)

	lightsInMap := make(Set)
	lightsSeen := make(Set)
	coordinateX := 0
	coordinateY := 0
	grid[Coordinate{X: coordinateX, Y: coordinateY}] = cornerA
	lightsInMap.Add(cornerA)
	lightsSeen.Add(cornerA)

	// fmt.Println("🚧 1", grid, lightsSeen)
	coordinateY++

	previousPoint := cornerA
	previousRowHeader := cornerA

	previousRowPoints := make(Set)
	previousRowPoints.Add(cornerA)
	
	for {
		var connection string
		var found bool

		if coordinateY == squareSize {
			// find first point in next row
			for previousRowPoint := range previousRowPoints {
				for previousRowConnection := range pointConnections[previousRowPoint] {
					lightsSeen.Add(previousRowConnection)
				}
			}

			connection, found = lightMap.getNextRowFirstPoint(
				previousRowHeader,
				pointConnections,
				lightsInMap,
				lightsSeen,
			)

			if !found {
				fmt.Println("💣")
				break
			}

			previousRowHeader = connection
			coordinateX++
			coordinateY = 0
			previousRowPoints = make(Set)

		} else if coordinateX == 0 {
			connection, found = lightMap.getNextPointinFirstRow(
				previousPoint,
				pointConnections,
				lightsInMap,
			)

			if !found {
				fmt.Println("💣")
				break
			}
		} else {
			connection, found = lightMap.getNextPoint(
				previousPoint,
				pointConnections,
				lightsInMap,
				lightsSeen,
			)
			if !found {
				fmt.Println("💣")
				break
			}

		}

		lightsInMap.Add(connection)
		lightsSeen.Add(connection)
		
		grid[Coordinate{X: coordinateX, Y: coordinateY}] = connection
		// if connection == "1" || connection == "2" || connection == "3" || connection == "2026" {
		// 	fmt.Println("--", Coordinate{X: coordinateX, Y: coordinateY}, "==", connection)
		// }
		// fmt.Println(Coordinate{X: coordinateX, Y: coordinateY}, "=", connection)

		
		if coordinateX == squareSize - 1 && coordinateY == squareSize - 1 {
			break
		}

		previousRowPoints.Add(connection)
		
		previousPoint = connection
		coordinateY++
		
	}

	return grid
}

func detectTransformation(original, transformed []Coordinate) (func(Coordinate) Coordinate, bool) {
	if len(original) != len(transformed) || len(original) < 2 {
		return nil, false
	}

	// 4 rotations, with and without reflection.
	for reflection := 0; reflection < 2; reflection++ {
		for rotation := 0; rotation < 4; rotation++ {

			transform := func(point Coordinate) Coordinate {
				x, y := point.X, point.Y

				if reflection == 1 {
					x = -x
				}

				for range rotation {
					x, y = -y, x
				}

				return Coordinate{X: x, Y: y}
			}

			// Calculate translation using the first point.
			rotated := transform(original[0])

			dx := transformed[0].X - rotated.X
			dy := transformed[0].Y - rotated.Y

			// Verify against all points.
			valid := true

			for i, point := range original {
				result := transform(point)

				result.X += dx
				result.Y += dy

				if result != transformed[i] {
					valid = false
					break
				}
			}

			if valid {
				return func(point Coordinate) Coordinate {
					result := transform(point)
					result.X += dx
					result.Y += dy
					return result
				}, true
			}
		}
	}

	return nil, false
}
