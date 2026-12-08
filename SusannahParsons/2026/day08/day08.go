package day08

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

func Part1(text string) (string, error) {
	seed, start, length, err := parseInput(text)
	if err != nil {
		return "", err
	}
	return password(seed, start, length)
}

func Part2(text string) (string, error) {
	seed, start, length, err := parseInput(text)
	if err != nil {
		return "", err
	}
	if start > math.MaxInt64-100000000000000 {
		return "", fmt.Errorf("password start overflows after applying the security offset")
	}
	return password(seed, start+100000000000000, length)
}

func password(seed string, start int64, length int64) (string, error) {
	if length > int64(int(^uint(0)>>1)) {
		return "", fmt.Errorf("password length is too large")
	}
	if start-1 > math.MaxInt64-length {
		return "", fmt.Errorf("password range overflows")
	}
	result := make([]byte, int(length))
	for i := range result {
		character, err := characterAt(seed, start-1+int64(i))
		if err != nil {
			return "", err
		}
		result[i] = character
	}
	return string(result), nil
}

func characterAt(seed string, position int64) (byte, error) {
	if seed == "" {
		return 0, fmt.Errorf("seed is empty")
	}
	for position >= int64(len(seed)) {
		delta := position - int64(len(seed))
		step := firstStepAfter(delta)
		previousLength := triangular(step - 1)
		offset := delta - previousLength
		position = 2*step - 2 - offset
	}
	return seed[position], nil
}

func firstStepAfter(position int64) int64 {
	low, high := int64(0), int64(1)
	for !triangularGreater(high, position) {
		high *= 2
	}
	for low+1 < high {
		middle := low + (high-low)/2
		if triangularGreater(middle, position) {
			high = middle
		} else {
			low = middle
		}
	}
	return high
}

func triangularGreater(step, value int64) bool {
	if step%2 == 0 {
		return step/2 > value/(step+1)
	}
	return (step+1)/2 > value/step
}

func triangular(step int64) int64 {
	if step%2 == 0 {
		return (step / 2) * (step + 1)
	}
	return step * ((step + 1) / 2)
}

func parseInput(text string) (string, int64, int64, error) {
	var seed string
	var start, length int64
	seenSeed, seenStart, seenLength := false, false, false
	for lineNumber, line := range strings.Split(strings.TrimSpace(text), "\n") {
		line = strings.TrimSpace(strings.TrimSuffix(line, "\r"))
		if strings.HasPrefix(line, "Seed: ") {
			if seenSeed {
				return "", 0, 0, fmt.Errorf("duplicate seed at line %d", lineNumber+1)
			}
			seed = strings.TrimSpace(strings.TrimPrefix(line, "Seed: "))
			seenSeed = true
			continue
		}
		if strings.HasPrefix(line, "Password start: ") {
			if seenStart {
				return "", 0, 0, fmt.Errorf("duplicate password start at line %d", lineNumber+1)
			}
			value, err := strconv.ParseInt(strings.TrimSpace(strings.TrimPrefix(line, "Password start: ")), 10, 64)
			if err != nil || value < 1 {
				return "", 0, 0, fmt.Errorf("invalid password start at line %d", lineNumber+1)
			}
			start = value
			seenStart = true
			continue
		}
		if strings.HasPrefix(line, "Password length: ") {
			if seenLength {
				return "", 0, 0, fmt.Errorf("duplicate password length at line %d", lineNumber+1)
			}
			value, err := strconv.ParseInt(strings.TrimSpace(strings.TrimPrefix(line, "Password length: ")), 10, 64)
			if err != nil || value < 1 {
				return "", 0, 0, fmt.Errorf("invalid password length at line %d", lineNumber+1)
			}
			length = value
			seenLength = true
			continue
		}
		if line != "" {
			return "", 0, 0, fmt.Errorf("invalid input at line %d", lineNumber+1)
		}
	}
	if !seenSeed || seed == "" {
		return "", 0, 0, fmt.Errorf("seed is missing or empty")
	}
	if !seenStart {
		return "", 0, 0, fmt.Errorf("password start is missing")
	}
	if !seenLength {
		return "", 0, 0, fmt.Errorf("password length is missing")
	}
	return seed, start, length, nil
}
