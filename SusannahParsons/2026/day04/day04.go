package day04

import (
	"fmt"
	"strconv"
	"strings"
)

const colors = "roygbv"

func Part1(text string) (string, error) {
	text = strings.TrimSpace(text)
	if text == "" {
		return "", fmt.Errorf("barcode list is empty")
	}

	total := 0
	for lineNumber, barcode := range strings.Split(text, "\n") {
		barcode = strings.TrimSuffix(barcode, "\r")
		if barcode == "" {
			return "", fmt.Errorf("barcode at line %d is empty", lineNumber+1)
		}
		for i := 0; i < len(barcode); i++ {
			if barcode[i] != '?' && strings.IndexByte(colors, barcode[i]) < 0 {
				return "", fmt.Errorf("invalid barcode character %q at line %d, column %d", barcode[i], lineNumber+1, i+1)
			}
		}
		total += minimumInstructions(barcode)
	}
	return strconv.Itoa(total), nil
}

func Part2(text string) (string, error) {
	barcode := strings.NewReplacer("\r", "", "\n", "").Replace(text)
	if barcode == "" {
		return "", fmt.Errorf("barcode is empty")
	}
	for i := 0; i < len(barcode); i++ {
		if barcode[i] != '?' && strings.IndexByte(colors, barcode[i]) < 0 {
			return "", fmt.Errorf("invalid barcode character %q at position %d", barcode[i], i+1)
		}
	}
	return strconv.Itoa(minimumInstructions(barcode)), nil
}

func minimumInstructions(barcode string) int {
	for period := 1; period <= len(barcode); period++ {
		if period > len(barcode)/2 {
			valid := true
			for i := period; i < len(barcode); i++ {
				first, second := barcode[i-period], barcode[i]
				if first != '?' && second != '?' && first != second {
					valid = false
					break
				}
			}
			if valid {
				return period
			}
			continue
		}

		instructions := make([]byte, period)
		copy(instructions, barcode[:period])
		valid := true
		for i := period; i < len(barcode); i++ {
			color := barcode[i]
			if color == '?' {
				continue
			}
			slot := i % period
			if instructions[slot] != '?' && instructions[slot] != color {
				valid = false
				break
			}
			instructions[slot] = color
		}
		if valid {
			return period
		}
	}
	return len(barcode)
}
