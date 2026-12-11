package day11

import (
	"fmt"
	"math/big"
	"sort"
	"strings"
)

type operation uint8

const (
	add operation = iota
	subtractFrom
)

type comparison uint8

const (
	noComparison comparison = iota
	lessThan
	greaterThan
)

type instruction struct {
	operation  operation
	value      big.Int
	comparison comparison
	threshold  big.Int
}

func Part1(text string) (string, error) {
	instructions, err := parseProgram(text)
	if err != nil {
		return "", err
	}

	accumulator := big.NewInt(2026)
	for _, instruction := range instructions {
		if !instruction.applies(accumulator) {
			continue
		}
		switch instruction.operation {
		case add:
			accumulator.Add(accumulator, &instruction.value)
		case subtractFrom:
			accumulator.Sub(&instruction.value, accumulator)
		}
	}
	return accumulator.String(), nil
}

func Part2(text string) (string, error) {
	instructions, err := parseProgram(text)
	if err != nil {
		return "", err
	}

	targets := []integerRange{{low: big.NewInt(2026), high: big.NewInt(2026)}}
	for index := len(instructions) - 1; index >= 0; index-- {
		instruction := instructions[index]
		var previous []integerRange
		for _, target := range targets {
			inverse := inverseRange(target, instruction)
			if instruction.comparison == noComparison {
				previous = append(previous, inverse)
				continue
			}
			trueDomain, falseDomain := conditionRanges(instruction.comparison, &instruction.threshold)
			if clipped, ok := intersectRanges(inverse, trueDomain); ok {
				previous = append(previous, clipped)
			}
			if clipped, ok := intersectRanges(target, falseDomain); ok {
				previous = append(previous, clipped)
			}
		}
		targets = mergeRanges(previous)
	}
	count := new(big.Int)
	for _, target := range targets {
		size := new(big.Int).Sub(target.high, target.low)
		count.Add(count, size.Add(size, big.NewInt(1)))
	}
	return count.String(), nil
}

func parseProgram(text string) ([]instruction, error) {
	var instructions []instruction
	for lineNumber, line := range strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		instruction, err := parseInstruction(strings.Fields(line))
		if err != nil {
			return nil, fmt.Errorf("line %d: %w", lineNumber+1, err)
		}
		instructions = append(instructions, instruction)
	}
	if len(instructions) == 0 {
		return nil, fmt.Errorf("program is empty")
	}
	return instructions, nil
}

func parseInstruction(fields []string) (instruction, error) {
	var result instruction
	if len(fields) != 5 && len(fields) != 9 {
		return result, fmt.Errorf("expected an instruction with an optional condition")
	}
	if fields[0] != "acc" || fields[1] != "=" {
		return result, fmt.Errorf("expected instruction to start with \"acc =\"")
	}

	switch {
	case fields[2] == "acc" && fields[3] == "+":
		result.operation = add
	case fields[3] == "-" && fields[4] == "acc":
		result.operation = subtractFrom
	default:
		return result, fmt.Errorf("invalid accumulator operation")
	}

	valueText := fields[4]
	if result.operation == subtractFrom {
		valueText = fields[2]
	}
	if _, ok := result.value.SetString(valueText, 10); !ok {
		return result, fmt.Errorf("invalid integer %q", valueText)
	}

	if len(fields) == 9 {
		if fields[5] != "if" || fields[6] != "acc" {
			return result, fmt.Errorf("invalid condition")
		}
		switch fields[7] {
		case "<":
			result.comparison = lessThan
		case ">":
			result.comparison = greaterThan
		default:
			return result, fmt.Errorf("invalid comparison %q", fields[7])
		}
		if _, ok := result.threshold.SetString(fields[8], 10); !ok {
			return result, fmt.Errorf("invalid condition threshold %q", fields[8])
		}
	}
	return result, nil
}

func (instruction instruction) applies(accumulator *big.Int) bool {
	switch instruction.comparison {
	case noComparison:
		return true
	case lessThan:
		return accumulator.Cmp(&instruction.threshold) < 0
	case greaterThan:
		return accumulator.Cmp(&instruction.threshold) > 0
	default:
		return false
	}
}

type integerRange struct {
	low  *big.Int
	high *big.Int
}

func conditionRanges(comparison comparison, threshold *big.Int) (integerRange, integerRange) {
	thresholdMinusOne := new(big.Int).Sub(threshold, big.NewInt(1))
	thresholdPlusOne := new(big.Int).Add(threshold, big.NewInt(1))
	if comparison == lessThan {
		return integerRange{high: thresholdMinusOne}, integerRange{low: new(big.Int).Set(threshold)}
	}
	return integerRange{low: thresholdPlusOne}, integerRange{high: new(big.Int).Set(threshold)}
}

func inverseRange(output integerRange, instruction instruction) integerRange {
	switch instruction.operation {
	case add:
		return integerRange{
			low:  new(big.Int).Sub(output.low, &instruction.value),
			high: new(big.Int).Sub(output.high, &instruction.value),
		}
	case subtractFrom:
		return integerRange{
			low:  new(big.Int).Sub(&instruction.value, output.high),
			high: new(big.Int).Sub(&instruction.value, output.low),
		}
	default:
		return integerRange{}
	}
}

func intersectRanges(first, second integerRange) (integerRange, bool) {
	intersection := integerRange{
		low:  cloneInt(first.low),
		high: cloneInt(first.high),
	}
	if second.low != nil && (intersection.low == nil || second.low.Cmp(intersection.low) > 0) {
		intersection.low = new(big.Int).Set(second.low)
	}
	if second.high != nil && (intersection.high == nil || second.high.Cmp(intersection.high) < 0) {
		intersection.high = new(big.Int).Set(second.high)
	}
	if intersection.low != nil && intersection.high != nil &&
		intersection.low.Cmp(intersection.high) > 0 {
		return integerRange{}, false
	}
	return intersection, true
}

func mergeRanges(ranges []integerRange) []integerRange {
	sort.Slice(ranges, func(i, j int) bool {
		if ranges[i].low == nil {
			return ranges[j].low != nil
		}
		if ranges[j].low == nil {
			return false
		}
		return ranges[i].low.Cmp(ranges[j].low) < 0
	})
	merged := make([]integerRange, 0, len(ranges))
	for _, current := range ranges {
		if len(merged) == 0 {
			merged = append(merged, current)
			continue
		}
		previous := &merged[len(merged)-1]
		adjacent := previous.high == nil || current.low == nil ||
			new(big.Int).Add(previous.high, big.NewInt(1)).Cmp(current.low) >= 0
		if adjacent {
			if previous.high == nil || current.high == nil {
				previous.high = nil
			} else if current.high.Cmp(previous.high) > 0 {
				previous.high = current.high
			}
			continue
		}
		merged = append(merged, current)
	}
	return merged
}

func cloneInt(value *big.Int) *big.Int {
	if value == nil {
		return nil
	}
	return new(big.Int).Set(value)
}
