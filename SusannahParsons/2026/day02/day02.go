package day02

import (
	"fmt"
	"strconv"
	"strings"
)

const waypoints = "roygbv"

func Part1(text string) (string, error) {
	program, err := parseProgram(text)
	if err != nil {
		return "", err
	}

	position := 0
	var distance int64
	for i := 0; i < len(program); i++ {
		next := strings.IndexByte(waypoints, program[i])
		// Moving to the current color requires a full cycle, not zero steps.
		steps := (next-position+len(waypoints)-1)%len(waypoints) + 1
		distance += int64(steps)
		position = next
	}
	return strconv.FormatInt(distance, 10), nil
}

func Part2(text string) (string, error) {
	program, err := parseProgram(text)
	if err != nil {
		return "", err
	}
	var counts [len(waypoints)]int64
	for i := 0; i < len(program); i++ {
		counts[strings.IndexByte(waypoints, program[i])]++
	}

	position := 0
	var distance int64
	for remaining := len(program); remaining > 0; {
		for steps := len(waypoints); steps >= 1; steps-- {
			next := (position + steps) % len(waypoints)
			if counts[next] == 0 {
				continue
			}
			// After choosing a color, its remaining copies each move a full cycle.
			distance += int64(steps) + (counts[next]-1)*int64(len(waypoints))
			remaining -= int(counts[next])
			counts[next] = 0
			position = next
			break
		}
	}
	return strconv.FormatInt(distance, 10), nil
}

func parseProgram(text string) (string, error) {
	program := strings.TrimSpace(text)
	if program == "" {
		return "", fmt.Errorf("robot program is empty")
	}
	for i := 0; i < len(program); i++ {
		if strings.IndexByte(waypoints, program[i]) < 0 {
			return "", fmt.Errorf("invalid waypoint %q at instruction %d", program[i], i+1)
		}
	}
	return program, nil
}
