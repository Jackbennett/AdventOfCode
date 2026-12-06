package day06

import (
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
)

func Part1(text string) (string, error) {
	graph, err := parseGraph(text)
	if err != nil {
		return "", err
	}

	ids := make([]int, 0, len(graph))
	for id := range graph {
		ids = append(ids, id)
	}
	sort.Ints(ids)

	closestEccentricity := len(ids) + 1
	centerID, centerCount := 0, 0
	for _, start := range ids {
		distances := map[int]int{start: 0}
		queue := []int{start}
		eccentricity := 0
		for head := 0; head < len(queue); head++ {
			current := queue[head]
			for neighbor := range graph[current] {
				if _, visited := distances[neighbor]; visited {
					continue
				}
				distance := distances[current] + 1
				distances[neighbor] = distance
				queue = append(queue, neighbor)
				if distance > eccentricity {
					eccentricity = distance
				}
			}
		}
		if len(distances) != len(graph) {
			return "", fmt.Errorf("wire graph is disconnected")
		}
		switch {
		case eccentricity < closestEccentricity:
			closestEccentricity = eccentricity
			centerID = start
			centerCount = 1
		case eccentricity == closestEccentricity:
			centerCount++
		}
	}
	if centerCount != 1 {
		return "", fmt.Errorf("wire graph has %d equally central lights", centerCount)
	}
	return strconv.Itoa(centerID), nil
}

func Part2(text string) (string, error) {
	graph, err := parseGraph(text)
	if err != nil {
		return "", err
	}
	positions, err := placeLights(graph, []anchor{
		{id: 1, position: coordinate{x: 47, y: 30}},
		{id: 2, position: coordinate{x: 29, y: 59}},
		{id: 3, position: coordinate{x: 56, y: 35}},
	})
	if err != nil {
		return "", err
	}
	position, exists := positions[2026]
	if !exists {
		return "", fmt.Errorf("light 2026 is not in the wire graph")
	}
	return fmt.Sprintf("%d,%d", position.x, position.y), nil
}

type coordinate struct {
	x int
	y int
}

type anchor struct {
	id       int
	position coordinate
}

func placeLights(graph map[int]map[int]struct{}, anchors []anchor) (map[int]coordinate, error) {
	ids := make([]int, 0, len(graph))
	corners := make([]int, 0, 4)
	for id, neighbors := range graph {
		ids = append(ids, id)
		if len(neighbors) == 2 {
			corners = append(corners, id)
		}
	}
	sort.Ints(ids)
	sort.Ints(corners)
	if len(corners) != 4 {
		return nil, fmt.Errorf("expected 4 grid corners, found %d", len(corners))
	}

	side := int(math.Sqrt(float64(len(graph))))
	origin := corners[0]
	originDistances := graphDistances(graph, origin)
	axisCorner := 0
	for _, corner := range corners[1:] {
		if originDistances[corner] == side-1 {
			axisCorner = corner
			break
		}
	}
	if axisCorner == 0 {
		return nil, fmt.Errorf("could not identify adjacent grid corners")
	}
	axisDistances := graphDistances(graph, axisCorner)

	intrinsic := make(map[int]coordinate, len(graph))
	for _, id := range ids {
		distanceFromOrigin, hasOriginDistance := originDistances[id]
		distanceFromAxis, hasAxisDistance := axisDistances[id]
		if !hasOriginDistance || !hasAxisDistance {
			return nil, fmt.Errorf("wire graph is disconnected")
		}
		numerator := distanceFromOrigin - distanceFromAxis + side - 1
		if numerator%2 != 0 {
			return nil, fmt.Errorf("light %d has inconsistent grid distances", id)
		}
		x := numerator / 2
		y := distanceFromOrigin - x
		if x < 0 || x >= side || y < 0 || y >= side {
			return nil, fmt.Errorf("light %d is outside the inferred grid", id)
		}
		intrinsic[id] = coordinate{x: x, y: y}
	}

	for _, reference := range anchors {
		if _, exists := intrinsic[reference.id]; !exists {
			return nil, fmt.Errorf("anchor light %d is not in the wire graph", reference.id)
		}
	}

	var result map[int]coordinate
	matches := 0
	for _, swapAxes := range []bool{false, true} {
		for _, signX := range []int{1, -1} {
			for _, signY := range []int{1, -1} {
				first := anchors[0]
				translatedFirst := transform(intrinsic[first.id], swapAxes, signX, signY)
				offset := coordinate{
					x: first.position.x - translatedFirst.x,
					y: first.position.y - translatedFirst.y,
				}
				matchesAnchors := true
				for _, reference := range anchors[1:] {
					transformed := transform(intrinsic[reference.id], swapAxes, signX, signY)
					position := coordinate{x: transformed.x + offset.x, y: transformed.y + offset.y}
					if position != reference.position {
						matchesAnchors = false
						break
					}
				}
				if !matchesAnchors {
					continue
				}
				matches++
				result = make(map[int]coordinate, len(intrinsic))
				for id, position := range intrinsic {
					transformed := transform(position, swapAxes, signX, signY)
					result[id] = coordinate{x: transformed.x + offset.x, y: transformed.y + offset.y}
				}
			}
		}
	}
	if matches != 1 {
		return nil, fmt.Errorf("anchors identify %d grid orientations, expected exactly 1", matches)
	}
	return result, nil
}

func transform(position coordinate, swapAxes bool, signX, signY int) coordinate {
	if swapAxes {
		return coordinate{x: signX * position.y, y: signY * position.x}
	}
	return coordinate{x: signX * position.x, y: signY * position.y}
}

func graphDistances(graph map[int]map[int]struct{}, start int) map[int]int {
	distances := map[int]int{start: 0}
	queue := []int{start}
	for head := 0; head < len(queue); head++ {
		current := queue[head]
		for neighbor := range graph[current] {
			if _, visited := distances[neighbor]; visited {
				continue
			}
			distances[neighbor] = distances[current] + 1
			queue = append(queue, neighbor)
		}
	}
	return distances
}

func parseGraph(text string) (map[int]map[int]struct{}, error) {
	text = strings.TrimSpace(text)
	if text == "" {
		return nil, fmt.Errorf("wire instructions are empty")
	}

	graph := make(map[int]map[int]struct{})
	defined := make(map[int]struct{})
	for lineNumber, line := range strings.Split(text, "\n") {
		line = strings.TrimSuffix(line, "\r")
		parts := strings.SplitN(line, "-", 2)
		if len(parts) != 2 {
			return nil, fmt.Errorf("invalid wire instruction at line %d", lineNumber+1)
		}
		id, err := parseID(parts[0])
		if err != nil {
			return nil, fmt.Errorf("invalid light ID at line %d: %w", lineNumber+1, err)
		}
		if _, exists := defined[id]; exists {
			return nil, fmt.Errorf("light %d is listed more than once", id)
		}
		defined[id] = struct{}{}
		if graph[id] == nil {
			graph[id] = make(map[int]struct{})
		}

		neighbors := strings.TrimSpace(parts[1])
		if neighbors == "" {
			continue
		}
		for _, neighborText := range strings.Split(neighbors, ",") {
			neighbor, err := parseID(neighborText)
			if err != nil {
				return nil, fmt.Errorf("invalid neighbor at line %d: %w", lineNumber+1, err)
			}
			if neighbor == id {
				return nil, fmt.Errorf("light %d cannot connect to itself", id)
			}
			if graph[neighbor] == nil {
				graph[neighbor] = make(map[int]struct{})
			}
			graph[id][neighbor] = struct{}{}
			graph[neighbor][id] = struct{}{}
		}
	}
	if len(graph) == 0 {
		return nil, fmt.Errorf("wire instructions contain no lights")
	}
	side := int(math.Sqrt(float64(len(graph))))
	if side*side != len(graph) {
		return nil, fmt.Errorf("%d lights do not form a square grid", len(graph))
	}
	return graph, nil
}

func parseID(text string) (int, error) {
	text = strings.TrimSpace(text)
	id, err := strconv.Atoi(text)
	if err != nil || id < 0 {
		return 0, fmt.Errorf("expected a nonnegative integer, got %q", text)
	}
	return id, nil
}
