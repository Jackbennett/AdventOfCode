package day10

import (
	"container/heap"
	"encoding/binary"
	"fmt"
	"math"
	"math/big"
	"sort"
	"strings"
)

type position struct {
	row int
	col int
}

type region struct {
	grid     [][]byte
	robots   []position
	shelters []position
}

func Part1(text string) (string, error) {
	regions, err := parseRegions(text)
	if err != nil {
		return "", err
	}

	product := big.NewInt(1)
	for index, area := range regions {
		minimum, err := minimumInstructions(area)
		if err != nil {
			return "", fmt.Errorf("region %d: %w", index+1, err)
		}
		product.Mul(product, big.NewInt(int64(minimum)))
	}
	return product.String(), nil
}

func Part2(text string) (string, error) {
	regions, err := parseRegions(text)
	if err != nil {
		return "", err
	}

	product := big.NewInt(1)
	for index, area := range regions {
		minimum, err := minimumBroadcastInstructions(area)
		if err != nil {
			return "", fmt.Errorf("region %d: %w", index+1, err)
		}
		product.Mul(product, big.NewInt(int64(minimum)))
	}
	return product.String(), nil
}

func parseRegions(text string) ([]region, error) {
	var regions []region
	var lines []string
	finishRegion := func() error {
		if len(lines) == 0 {
			return nil
		}
		area, err := parseRegion(lines)
		if err != nil {
			return err
		}
		regions = append(regions, area)
		lines = nil
		return nil
	}

	for _, line := range strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n") {
		if strings.TrimSpace(line) == "" {
			if err := finishRegion(); err != nil {
				return nil, err
			}
			continue
		}
		lines = append(lines, line)
	}
	if err := finishRegion(); err != nil {
		return nil, err
	}
	if len(regions) == 0 {
		return nil, fmt.Errorf("input contains no regions")
	}
	return regions, nil
}

func parseRegion(lines []string) (region, error) {
	area := region{grid: make([][]byte, len(lines))}
	width := len(lines[0])
	if width == 0 {
		return region{}, fmt.Errorf("region contains an empty row")
	}
	for row, line := range lines {
		if len(line) != width {
			return region{}, fmt.Errorf("row %d has width %d, want %d", row+1, len(line), width)
		}
		area.grid[row] = []byte(line)
		for col, tile := range area.grid[row] {
			switch tile {
			case '#', '.':
			case '@':
				area.robots = append(area.robots, position{row, col})
			case 'S':
				area.shelters = append(area.shelters, position{row, col})
			default:
				return region{}, fmt.Errorf("invalid tile %q at row %d, column %d", tile, row+1, col+1)
			}
		}
	}
	if len(area.robots) == 0 {
		return region{}, fmt.Errorf("region contains no robots")
	}
	if len(area.shelters) < len(area.robots) {
		return region{}, fmt.Errorf("region has %d robots but only %d shelters", len(area.robots), len(area.shelters))
	}
	return area, nil
}

func minimumInstructions(area region) (int, error) {
	costs := make([][]int, len(area.robots))
	for robotIndex, robot := range area.robots {
		distances := distancesFrom(area.grid, robot)
		costs[robotIndex] = make([]int, len(area.shelters))
		for shelterIndex, shelter := range area.shelters {
			costs[robotIndex][shelterIndex] = distances[shelter.row][shelter.col]
		}
	}
	return minimumAssignment(costs)
}

type broadcastNode struct {
	key   string
	steps int
	score int
}

type broadcastQueue []broadcastNode

func (queue broadcastQueue) Len() int { return len(queue) }
func (queue broadcastQueue) Less(i, j int) bool {
	if queue[i].score == queue[j].score {
		return queue[i].steps > queue[j].steps
	}
	return queue[i].score < queue[j].score
}
func (queue broadcastQueue) Swap(i, j int) { queue[i], queue[j] = queue[j], queue[i] }
func (queue *broadcastQueue) Push(value any) {
	*queue = append(*queue, value.(broadcastNode))
}
func (queue *broadcastQueue) Pop() any {
	old := *queue
	last := old[len(old)-1]
	*queue = old[:len(old)-1]
	return last
}

func minimumBroadcastInstructions(area region) (int, error) {
	height, width := len(area.grid), len(area.grid[0])
	grid := make([]byte, height*width)
	for row := range area.grid {
		copy(grid[row*width:], area.grid[row])
	}
	shelterDistances := make([][]int, len(grid))
	for cell := range shelterDistances {
		shelterDistances[cell] = make([]int, len(area.shelters))
		for shelter := range shelterDistances[cell] {
			shelterDistances[cell][shelter] = -1
		}
	}
	for shelterIndex, shelter := range area.shelters {
		distances := distancesFrom(area.grid, shelter)
		for row := range distances {
			for col, distance := range distances[row] {
				shelterDistances[row*width+col][shelterIndex] = distance
			}
		}
	}

	positions := make([]int, len(area.robots))
	for index, robot := range area.robots {
		positions[index] = robot.row*width + robot.col
	}
	sort.Ints(positions)
	start := encodePositions(positions)
	startHeuristic, reachable := broadcastHeuristic(positions, shelterDistances)
	if !reachable {
		return 0, fmt.Errorf("cannot reach a distinct shelter from every robot")
	}
	queue := &broadcastQueue{{key: start, score: startHeuristic}}
	heap.Init(queue)
	best := map[string]int{start: 0}
	deltas := [...]int{1, -1, width, -width}
	for queue.Len() > 0 {
		node := heap.Pop(queue).(broadcastNode)
		if steps, ok := best[node.key]; !ok || steps != node.steps {
			continue
		}
		current := decodePositions(node.key)
		if allInShelters(current, grid) {
			return node.steps, nil
		}
		for _, delta := range deltas {
			next := moveBroadcast(grid, width, current, delta)
			key := encodePositions(next)
			nextSteps := node.steps + 1
			if steps, ok := best[key]; ok && steps <= nextSteps {
				continue
			}
			heuristic, reachable := broadcastHeuristic(next, shelterDistances)
			if !reachable {
				continue
			}
			best[key] = nextSteps
			heap.Push(queue, broadcastNode{
				key:   key,
				steps: nextSteps,
				score: nextSteps + heuristic,
			})
		}
	}
	return 0, fmt.Errorf("no broadcast instruction sequence reaches all shelters")
}

func broadcastHeuristic(positions []int, shelterDistances [][]int) (int, bool) {
	costs := make([][]int, len(positions))
	maximumNearest := 0
	for robot, position := range positions {
		costs[robot] = shelterDistances[position]
		nearest := math.MaxInt
		for _, distance := range costs[robot] {
			if distance >= 0 && distance < nearest {
				nearest = distance
			}
		}
		if nearest == math.MaxInt {
			return 0, false
		}
		if nearest > maximumNearest {
			maximumNearest = nearest
		}
	}
	assignment, err := minimumAssignment(costs)
	if err != nil {
		return 0, false
	}
	average := (assignment + len(positions) - 1) / len(positions)
	if average > maximumNearest {
		maximumNearest = average
	}
	return maximumNearest, true
}

func allInShelters(positions []int, grid []byte) bool {
	for _, position := range positions {
		if grid[position] != 'S' {
			return false
		}
	}
	return true
}

func moveBroadcast(grid []byte, width int, positions []int, delta int) []int {
	height := len(grid) / width
	moving := make([]bool, len(positions))
	for index, position := range positions {
		target := position + delta
		if target < 0 || target >= len(grid) || grid[target] == '#' {
			continue
		}
		if delta == 1 && position%width == width-1 || delta == -1 && position%width == 0 {
			continue
		}
		if delta == width && position/width == height-1 || delta == -width && position/width == 0 {
			continue
		}
		moving[index] = true
	}
	if delta > 0 {
		for index := len(positions) - 1; index >= 0; index-- {
			if !moving[index] {
				continue
			}
			target := positions[index] + delta
			occupant := sort.SearchInts(positions, target)
			if occupant < len(positions) && positions[occupant] == target && !moving[occupant] {
				moving[index] = false
			}
		}
	} else {
		for index := range positions {
			if !moving[index] {
				continue
			}
			target := positions[index] + delta
			occupant := sort.SearchInts(positions, target)
			if occupant < len(positions) && positions[occupant] == target && !moving[occupant] {
				moving[index] = false
			}
		}
	}
	next := append([]int(nil), positions...)
	for index := range next {
		if moving[index] {
			next[index] += delta
		}
	}
	sort.Ints(next)
	return next
}

func encodePositions(positions []int) string {
	encoded := make([]byte, 4*len(positions))
	for index, position := range positions {
		binary.LittleEndian.PutUint32(encoded[index*4:], uint32(position))
	}
	return string(encoded)
}

func decodePositions(key string) []int {
	positions := make([]int, len(key)/4)
	for index := range positions {
		positions[index] = int(binary.LittleEndian.Uint32([]byte(key[index*4 : index*4+4])))
	}
	return positions
}

func distancesFrom(grid [][]byte, start position) [][]int {
	height, width := len(grid), len(grid[0])
	distances := make([][]int, height)
	for row := range distances {
		distances[row] = make([]int, width)
		for col := range distances[row] {
			distances[row][col] = -1
		}
	}
	queue := []position{start}
	distances[start.row][start.col] = 0
	for head := 0; head < len(queue); head++ {
		current := queue[head]
		for _, next := range [...]position{
			{current.row - 1, current.col},
			{current.row + 1, current.col},
			{current.row, current.col - 1},
			{current.row, current.col + 1},
		} {
			if next.row < 0 || next.row >= height || next.col < 0 || next.col >= width ||
				grid[next.row][next.col] == '#' || distances[next.row][next.col] >= 0 {
				continue
			}
			distances[next.row][next.col] = distances[current.row][current.col] + 1
			queue = append(queue, next)
		}
	}
	return distances
}

func minimumAssignment(costs [][]int) (int, error) {
	robots, shelters := len(costs), len(costs[0])
	if robots > shelters {
		return 0, fmt.Errorf("not enough shelters for all robots")
	}
	const unreachable = math.MaxInt / 4
	u, v := make([]int, robots+1), make([]int, shelters+1)
	matchedRobot, previous := make([]int, shelters+1), make([]int, shelters+1)

	for robot := 1; robot <= robots; robot++ {
		matchedRobot[0] = robot
		column := 0
		minimum := make([]int, shelters+1)
		used := make([]bool, shelters+1)
		for shelter := 1; shelter <= shelters; shelter++ {
			minimum[shelter] = unreachable
		}
		for {
			used[column] = true
			currentRobot := matchedRobot[column]
			delta, nextColumn := unreachable, 0
			for shelter := 1; shelter <= shelters; shelter++ {
				if used[shelter] {
					continue
				}
				cost := costs[currentRobot-1][shelter-1]
				if cost < 0 {
					cost = unreachable
				}
				reduced := cost - u[currentRobot] - v[shelter]
				if reduced < minimum[shelter] {
					minimum[shelter] = reduced
					previous[shelter] = column
				}
				if minimum[shelter] < delta {
					delta, nextColumn = minimum[shelter], shelter
				}
			}
			if delta >= unreachable {
				return 0, fmt.Errorf("cannot reach a distinct shelter from every robot")
			}
			for shelter := 0; shelter <= shelters; shelter++ {
				if used[shelter] {
					u[matchedRobot[shelter]] += delta
					v[shelter] -= delta
				} else {
					minimum[shelter] -= delta
				}
			}
			column = nextColumn
			if matchedRobot[column] == 0 {
				break
			}
		}
		for {
			prior := previous[column]
			matchedRobot[column] = matchedRobot[prior]
			column = prior
			if column == 0 {
				break
			}
		}
	}

	total := 0
	for shelter := 1; shelter <= shelters; shelter++ {
		if matchedRobot[shelter] == 0 {
			continue
		}
		cost := costs[matchedRobot[shelter]-1][shelter-1]
		if cost < 0 {
			return 0, fmt.Errorf("cannot reach a distinct shelter from every robot")
		}
		total += cost
	}
	return total, nil
}
