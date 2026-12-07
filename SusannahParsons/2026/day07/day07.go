package day07

import (
	"fmt"
	"math/big"
	"sort"
	"strconv"
	"strings"
)

type ruleKind uint8

const (
	fixedRule ruleKind = iota
	offsetRule
	midpointRule
)

type coordinate struct {
	x int64
	y int64
}

type rule struct {
	kind   ruleKind
	name   string
	value  coordinate
	offset coordinate
	first  string
	second string
	line   int
}

func Part1(text string) (string, error) {
	rules, err := parseRules(text)
	if err != nil {
		return "", err
	}
	positions, err := resolve(rules, "SHOVEL")
	if err != nil {
		return "", err
	}
	position := positions["SHOVEL"]
	return fmt.Sprintf("%d,%d", position.x, position.y), nil
}

func Part2(text string) (string, error) {
	rules, err := parseRules(text)
	if err != nil {
		return "", err
	}
	position, err := solveCoordinate(rules, "X")
	if err != nil {
		return "", err
	}
	return position, nil
}

func parseRules(text string) ([]rule, error) {
	text = strings.TrimSpace(text)
	if text == "" {
		return nil, fmt.Errorf("location instructions are empty")
	}

	lines := strings.Split(text, "\n")
	rules := make([]rule, 0, len(lines))
	for lineNumber, line := range lines {
		line = strings.TrimSuffix(line, "\r")
		fields := strings.Fields(line)
		if len(fields) == 4 && fields[1] == "is" && fields[2] == "at" {
			position, err := parseCoordinate(fields[3])
			if err != nil {
				return nil, fmt.Errorf("line %d: %w", lineNumber+1, err)
			}
			rules = append(rules, rule{
				kind: fixedRule, name: fields[0], value: position, line: lineNumber + 1,
			})
			continue
		}
		if len(fields) == 5 && fields[1] == "is" && fields[3] == "from" {
			offset, err := parseCoordinate(fields[2])
			if err != nil {
				return nil, fmt.Errorf("line %d: %w", lineNumber+1, err)
			}
			rules = append(rules, rule{
				kind: offsetRule, name: fields[0], offset: offset, first: fields[4], line: lineNumber + 1,
			})
			continue
		}
		if len(fields) == 6 && fields[1] == "is" && fields[2] == "between" && fields[4] == "and" {
			rules = append(rules, rule{
				kind: midpointRule, name: fields[0], first: fields[3], second: fields[5], line: lineNumber + 1,
			})
			continue
		}
		return nil, fmt.Errorf("invalid location instruction at line %d", lineNumber+1)
	}
	return rules, nil
}

func parseCoordinate(text string) (coordinate, error) {
	parts := strings.Split(text, ",")
	if len(parts) != 2 {
		return coordinate{}, fmt.Errorf("invalid coordinate %q", text)
	}
	x, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil {
		return coordinate{}, fmt.Errorf("invalid x coordinate %q", parts[0])
	}
	y, err := strconv.ParseInt(parts[1], 10, 64)
	if err != nil {
		return coordinate{}, fmt.Errorf("invalid y coordinate %q", parts[1])
	}
	return coordinate{x: x, y: y}, nil
}

func resolve(rules []rule, target string) (map[string]coordinate, error) {
	positions := make(map[string]coordinate)
	assign := func(name string, position coordinate, line int) (bool, error) {
		if existing, known := positions[name]; known {
			if existing != position {
				return false, fmt.Errorf("conflicting coordinates for %s at line %d: got %d,%d and %d,%d",
					name, line, existing.x, existing.y, position.x, position.y)
			}
			return false, nil
		}
		positions[name] = position
		return true, nil
	}

	for {
		changed := false
		for _, current := range rules {
			var err error
			switch current.kind {
			case fixedRule:
				var added bool
				added, err = assign(current.name, current.value, current.line)
				changed = changed || added
			case offsetRule:
				if base, known := positions[current.first]; known {
					var added bool
					added, err = assign(current.name, coordinate{
						x: base.x + current.offset.x, y: base.y + current.offset.y,
					}, current.line)
					changed = changed || added
				}
				if err == nil {
					if position, known := positions[current.name]; known {
						var added bool
						added, err = assign(current.first, coordinate{
							x: position.x - current.offset.x, y: position.y - current.offset.y,
						}, current.line)
						changed = changed || added
					}
				}

			case midpointRule:
				center, hasCenter := positions[current.name]
				first, hasFirst := positions[current.first]
				second, hasSecond := positions[current.second]
				if hasFirst && hasSecond {
					if (first.x+second.x)%2 != 0 || (first.y+second.y)%2 != 0 {
						err = fmt.Errorf("line %d gives a non-integer midpoint for %s", current.line, current.name)
					} else {
						var added bool
						added, err = assign(current.name, coordinate{
							x: (first.x + second.x) / 2, y: (first.y + second.y) / 2,
						}, current.line)
						changed = changed || added
					}
				}
				if err == nil && hasCenter && hasFirst {
					var added bool
					added, err = assign(current.second, coordinate{
						x: 2*center.x - first.x, y: 2*center.y - first.y,
					}, current.line)
					changed = changed || added
				}
				if err == nil && hasCenter && hasSecond {
					var added bool
					added, err = assign(current.first, coordinate{
						x: 2*center.x - second.x, y: 2*center.y - second.y,
					}, current.line)
					changed = changed || added
				}
			}
			if err != nil {
				return nil, err
			}
		}
		if !changed {
			if _, found := positions[target]; found {
				return positions, nil
			}
			return nil, fmt.Errorf("could not determine coordinates for %s", target)
		}
	}
}

type equation struct {
	coefficients map[int]*big.Rat
	x            *big.Rat
	y            *big.Rat
	line         int
}

func solveCoordinate(rules []rule, target string) (string, error) {
	nameSet := make(map[string]struct{})
	for _, current := range rules {
		nameSet[current.name] = struct{}{}
		if current.kind != fixedRule {
			nameSet[current.first] = struct{}{}
		}
		if current.kind == midpointRule {
			nameSet[current.second] = struct{}{}
		}
	}
	names := make([]string, 0, len(nameSet))
	for name := range nameSet {
		names = append(names, name)
	}
	sort.Strings(names)
	indices := make(map[string]int, len(names))
	for i, name := range names {
		indices[name] = i
	}
	targetIndex, exists := indices[target]
	if !exists {
		return "", fmt.Errorf("location %s is not mentioned in the instructions", target)
	}

	pivots := make(map[int]*equation)
	for _, current := range rules {
		row := &equation{
			coefficients: make(map[int]*big.Rat),
			x:            new(big.Rat),
			y:            new(big.Rat),
			line:         current.line,
		}
		switch current.kind {
		case fixedRule:
			addCoefficient(row.coefficients, indices[current.name], 1)
			row.x.SetInt64(current.value.x)
			row.y.SetInt64(current.value.y)
		case offsetRule:
			addCoefficient(row.coefficients, indices[current.name], 1)
			addCoefficient(row.coefficients, indices[current.first], -1)
			row.x.SetInt64(current.offset.x)
			row.y.SetInt64(current.offset.y)
		case midpointRule:
			addCoefficient(row.coefficients, indices[current.name], 2)
			addCoefficient(row.coefficients, indices[current.first], -1)
			addCoefficient(row.coefficients, indices[current.second], -1)
		}

		for len(row.coefficients) > 0 {
			pivotColumn := smallestColumn(row.coefficients)
			pivot, hasPivot := pivots[pivotColumn]
			if hasPivot {
				subtractEquation(row, pivot, row.coefficients[pivotColumn])
				continue
			}
			normalizeEquation(row, row.coefficients[pivotColumn])
			pivots[pivotColumn] = row
			break
		}
		if len(row.coefficients) == 0 && (row.x.Sign() != 0 || row.y.Sign() != 0) {
			return "", fmt.Errorf("inconsistent location constraints at line %d", row.line)
		}
	}

	row, determined := pivots[targetIndex]
	if !determined {
		return "", fmt.Errorf("coordinates for %s are underdetermined", target)
	}
	row = cloneEquation(row)
	for column := len(names) - 1; column > targetIndex; column-- {
		factor, contains := row.coefficients[column]
		if !contains {
			continue
		}
		if pivot, hasPivot := pivots[column]; hasPivot {
			subtractEquation(row, pivot, factor)
		}
	}
	if len(row.coefficients) != 1 || row.coefficients[targetIndex].Cmp(big.NewRat(1, 1)) != 0 {
		return "", fmt.Errorf("coordinates for %s are underdetermined", target)
	}
	if row.x.Denom().Cmp(big.NewInt(1)) != 0 || row.y.Denom().Cmp(big.NewInt(1)) != 0 {
		return "", fmt.Errorf("coordinates for %s are not integers", target)
	}
	return row.x.Num().String() + "," + row.y.Num().String(), nil
}

func addCoefficient(coefficients map[int]*big.Rat, column, value int) {
	updated := new(big.Rat).SetInt64(int64(value))
	if existing, found := coefficients[column]; found {
		updated.Add(updated, existing)
	}
	if updated.Sign() == 0 {
		delete(coefficients, column)
	} else {
		coefficients[column] = updated
	}
}

func smallestColumn(coefficients map[int]*big.Rat) int {
	smallest := int(^uint(0) >> 1)
	for column := range coefficients {
		if column < smallest {
			smallest = column
		}
	}
	return smallest
}

func normalizeEquation(row *equation, divisor *big.Rat) {
	for column, coefficient := range row.coefficients {
		row.coefficients[column] = new(big.Rat).Quo(coefficient, divisor)
	}
	row.x.Quo(row.x, divisor)
	row.y.Quo(row.y, divisor)
}

func subtractEquation(row, other *equation, factor *big.Rat) {
	for column, coefficient := range other.coefficients {
		updated := new(big.Rat).Mul(factor, coefficient)
		if existing, found := row.coefficients[column]; found {
			updated.Sub(existing, updated)
		} else {
			updated.Neg(updated)
		}
		if updated.Sign() == 0 {
			delete(row.coefficients, column)
		} else {
			row.coefficients[column] = updated
		}
	}
	row.x.Sub(row.x, new(big.Rat).Mul(factor, other.x))
	row.y.Sub(row.y, new(big.Rat).Mul(factor, other.y))
}

func cloneEquation(row *equation) *equation {
	clone := &equation{
		coefficients: make(map[int]*big.Rat, len(row.coefficients)),
		x:            new(big.Rat).Set(row.x),
		y:            new(big.Rat).Set(row.y),
		line:         row.line,
	}
	for column, coefficient := range row.coefficients {
		clone.coefficients[column] = new(big.Rat).Set(coefficient)
	}
	return clone
}
