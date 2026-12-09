package day09

import (
	"fmt"
	"math/big"
	"strings"
)

type direction uint8

const (
	up direction = iota
	right
	down
	left
)

type cell struct {
	row int
	col int
}

var tileConnections = map[byte][2]direction{
	'|': {up, down},
	'-': {left, right},
	'F': {right, down},
	'7': {left, down},
	'L': {up, right},
	'J': {up, left},
}

func Part1(text string) (string, error) {
	grid, err := parseGrid(text)
	if err != nil {
		return "", err
	}

	domains := make([][]uint8, len(grid))
	for row := range grid {
		domains[row] = make([]uint8, len(grid[row]))
		for col, tile := range grid[row] {
			switch tile {
			case '#':
				continue
			case '.':
				domains[row][col] = allPipeShapes
			default:
				domains[row][col] = 1 << pipeShapeIndex[tile]
			}
		}
	}
	if err := propagate(grid, domains); err != nil {
		return "", err
	}

	total := new(big.Int)
	for row := range grid {
		for col, tile := range grid[row] {
			if tile == '#' {
				continue
			}
			domain := domains[row][col]
			if tile == '.' && domain&(domain-1) != 0 {
				continue
			}
			shape := tile
			if tile == '.' {
				shape = pipeShapeAt(domain)
			}
			base, ok := printTime[shape]
			if !ok {
				return "", fmt.Errorf("cannot determine pipe at row %d, column %d", row+1, col+1)
			}
			factor := 1 + row + 1000*col
			contribution := new(big.Int).Mul(big.NewInt(int64(base)), big.NewInt(int64(factor)))
			total.Add(total, contribution)
		}
	}
	return total.String(), nil
}

const allPipeShapes uint8 = 0b111111

var pipeShapes = []byte{'|', '-', 'F', '7', 'L', 'J'}

var pipeShapeIndex = map[byte]uint{
	'|': 0,
	'-': 1,
	'F': 2,
	'7': 3,
	'L': 4,
	'J': 5,
}

var printTime = map[byte]int{
	'|': 2,
	'-': 3,
	'F': 5,
	'7': 7,
	'L': 11,
	'J': 13,
}

func parseGrid(text string) ([][]byte, error) {
	text = strings.TrimSpace(text)
	if text == "" {
		return nil, fmt.Errorf("mainboard is empty")
	}
	lines := strings.Split(text, "\n")
	width := -1
	grid := make([][]byte, len(lines))
	for row, line := range lines {
		line = strings.TrimSuffix(line, "\r")
		if width < 0 {
			width = len(line)
			if width == 0 {
				return nil, fmt.Errorf("mainboard row %d is empty", row+1)
			}
		} else if len(line) != width {
			return nil, fmt.Errorf("mainboard row %d has width %d, want %d", row+1, len(line), width)
		}
		for col := 0; col < len(line); col++ {
			if line[col] != '#' && line[col] != '.' {
				if _, ok := pipeShapeIndex[line[col]]; !ok {
					return nil, fmt.Errorf("invalid tile %q at row %d, column %d", line[col], row+1, col+1)
				}
			}
		}
		grid[row] = []byte(line)
	}
	return grid, nil
}

func propagate(grid [][]byte, domains [][]uint8) error {
	height, width := len(grid), len(grid[0])
	for {
		changed := false
		for row := 0; row < height; row++ {
			for col := 0; col < width; col++ {
				if grid[row][col] == '#' {
					continue
				}
				for dir := up; dir <= left; dir++ {
					nextRow, nextCol := row+rowDelta(dir), col+colDelta(dir)
					if nextRow < 0 || nextRow >= height || nextCol < 0 || nextCol >= width ||
						grid[nextRow][nextCol] == '#' {
						updated := domains[row][col] & shapesWithout(dir)
						if updated == 0 {
							return fmt.Errorf("no valid pipe at row %d, column %d", row+1, col+1)
						}
						if updated != domains[row][col] {
							domains[row][col] = updated
							changed = true
						}
						continue
					}

					neighborDir := opposite(dir)
					currentDomain, neighborDomain := domains[row][col], domains[nextRow][nextCol]
					updatedCurrent, updatedNeighbor := uint8(0), uint8(0)
					for current := range pipeShapes {
						if currentDomain&(1<<current) == 0 {
							continue
						}
						currentConnects := shapeConnects(pipeShapes[current], dir)
						for neighbor := range pipeShapes {
							if neighborDomain&(1<<neighbor) == 0 {
								continue
							}
							if currentConnects == shapeConnects(pipeShapes[neighbor], neighborDir) {
								updatedCurrent |= 1 << current
								updatedNeighbor |= 1 << neighbor
							}
						}
					}
					if updatedCurrent == 0 || updatedNeighbor == 0 {
						return fmt.Errorf("incompatible pipes at row %d, column %d", row+1, col+1)
					}
					if updatedCurrent != currentDomain {
						domains[row][col] = updatedCurrent
						changed = true
					}
					if updatedNeighbor != neighborDomain {
						domains[nextRow][nextCol] = updatedNeighbor
						changed = true
					}
				}
			}
		}
		if !changed {
			return nil
		}
	}
}

func shapesWithout(dir direction) uint8 {
	var mask uint8
	for index, shape := range pipeShapes {
		if !shapeConnects(shape, dir) {
			mask |= 1 << index
		}
	}
	return mask
}

func shapeConnects(shape byte, dir direction) bool {
	connections := tileConnections[shape]
	return connections[0] == dir || connections[1] == dir
}

func pipeShapeAt(domain uint8) byte {
	for index, shape := range pipeShapes {
		if domain&(1<<index) != 0 {
			return shape
		}
	}
	return 0
}

func rowDelta(dir direction) int {
	switch dir {
	case up:
		return -1
	case down:
		return 1
	default:
		return 0
	}
}

func colDelta(dir direction) int {
	switch dir {
	case left:
		return -1
	case right:
		return 1
	default:
		return 0
	}
}

func opposite(dir direction) direction {
	return (dir + 2) % 4
}
