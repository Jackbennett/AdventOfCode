package day03

import (
	"fmt"
	"strconv"
	"strings"
)

func Part1(text string) (string, error) {
	grid, err := parseMap(text)
	if err != nil {
		return "", err
	}

	height, width := len(grid), len(grid[0])
	squares := 0
	for row := 0; row < height; row++ {
		for col := 0; col < width; col++ {
			if grid[row][col] != '#' {
				continue
			}
			maxSide := height - row
			if width-col < maxSide {
				maxSide = width - col
			}
			for side := 1; side < maxSide; side++ {
				if grid[row][col+side] == '#' &&
					grid[row+side][col] == '#' &&
					grid[row+side][col+side] == '#' {
					squares++
				}
			}
		}
	}
	return strconv.Itoa(squares), nil
}

func Part2(text string) (string, error) {
	grid, err := parseMap(text)
	if err != nil {
		return "", err
	}

	type point struct {
		row int
		col int
	}
	trees := make([]point, 0)
	for row := range grid {
		for col, cell := range grid[row] {
			if cell == '#' {
				trees = append(trees, point{row: row, col: col})
			}
		}
	}

	squares := 0
	for i, first := range trees {
		for _, second := range trees[i+1:] {
			dr, dc := second.row-first.row, second.col-first.col
			if dr < 0 || (dr == 0 && dc < 0) {
				dr, dc = -dr, -dc
			}

			otherDR, otherDC := -dc, dr
			if otherDR < 0 || (otherDR == 0 && otherDC < 0) {
				otherDR, otherDC = -otherDR, -otherDC
			}
			if dr > otherDR || (dr == otherDR && dc >= otherDC) {
				continue
			}

			rowSum, colSum := first.row+second.row, first.col+second.col
			row3, col3 := rowSum-dc, colSum+dr
			row4, col4 := rowSum+dc, colSum-dr
			if row3%2 != 0 || col3%2 != 0 || row4%2 != 0 || col4%2 != 0 {
				continue
			}
			row3, col3, row4, col4 = row3/2, col3/2, row4/2, col4/2
			if row3 >= 0 && row3 < len(grid) && col3 >= 0 && col3 < len(grid[0]) &&
				row4 >= 0 && row4 < len(grid) && col4 >= 0 && col4 < len(grid[0]) &&
				grid[row3][col3] == '#' && grid[row4][col4] == '#' {
				squares++
			}
		}
	}
	return strconv.Itoa(squares), nil
}

func parseMap(text string) ([][]byte, error) {
	text = strings.TrimSpace(text)
	if text == "" {
		return nil, fmt.Errorf("forest map is empty")
	}

	lines := strings.Split(text, "\n")
	width := -1
	grid := make([][]byte, len(lines))
	for row, line := range lines {
		line = strings.TrimSuffix(line, "\r")
		if width < 0 {
			width = len(line)
			if width == 0 {
				return nil, fmt.Errorf("forest map has an empty row at line %d", row+1)
			}
		} else if len(line) != width {
			return nil, fmt.Errorf("forest map row %d has width %d, want %d", row+1, len(line), width)
		}
		for col := 0; col < len(line); col++ {
			if line[col] != '#' && line[col] != '.' {
				return nil, fmt.Errorf("invalid map character %q at row %d, column %d", line[col], row+1, col+1)
			}
		}
		grid[row] = []byte(line)
	}
	return grid, nil
}
