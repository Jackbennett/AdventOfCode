package day09

import (
	"fmt"
	"math/big"
)

type loopEdge struct {
	first  int
	second int
}

type unionChange struct {
	child      int
	parent     int
	parentSize int
	wasUnion   bool
}

type loopSolver struct {
	grid      [][]byte
	width     int
	active    []int
	edgeAt    [][4]int
	edges     []loopEdge
	edgeState []int8
	parent    []int
	size      []int
	edgeLog   []int
	unionLog  []unionChange
	selected  int
	closed    bool
}

func Part2(text string) (string, error) {
	grid, err := parseGrid(text)
	if err != nil {
		return "", err
	}
	solver, err := newLoopSolver(grid)
	if err != nil {
		return "", err
	}
	queue := append([]int(nil), solver.active...)
	if !solver.search(queue) {
		return "", fmt.Errorf("no single-loop repair satisfies the board")
	}
	return printTimeForSolution(solver)
}

func newLoopSolver(grid [][]byte) (*loopSolver, error) {
	height, width := len(grid), len(grid[0])
	solver := &loopSolver{
		grid:   grid,
		width:  width,
		edgeAt: make([][4]int, height*width),
		parent: make([]int, height*width),
		size:   make([]int, height*width),
	}
	for id := range solver.edgeAt {
		solver.parent[id] = id
		solver.size[id] = 1
		for dir := range solver.edgeAt[id] {
			solver.edgeAt[id][dir] = -1
		}
	}
	for row := range grid {
		for col, tile := range grid[row] {
			if tile == '#' {
				continue
			}
			id := row*width + col
			solver.active = append(solver.active, id)
			if col+1 < width && grid[row][col+1] != '#' {
				solver.addEdge(id, id+1, right, left)
			}
			if row+1 < height && grid[row+1][col] != '#' {
				solver.addEdge(id, id+width, down, up)
			}
		}
	}
	solver.edgeState = make([]int8, len(solver.edges))
	for edge := range solver.edgeState {
		solver.edgeState[edge] = -1
	}

	for _, id := range solver.active {
		row, col := id/width, id%width
		tile := grid[row][col]
		if tile == '.' {
			continue
		}
		connections := tileConnections[tile]
		for dir := up; dir <= left; dir++ {
			edge := solver.edgeAt[id][dir]
			connects := connections[0] == dir || connections[1] == dir
			if connects && edge < 0 {
				return nil, fmt.Errorf("fixed pipe at row %d, column %d points outside the board or into an obstruction", row+1, col+1)
			}
			if edge >= 0 {
				value := int8(0)
				if connects {
					value = 1
				}
				if !solver.setEdge(edge, value, nil) {
					return nil, fmt.Errorf("incompatible fixed pipe at row %d, column %d", row+1, col+1)
				}
			}
		}
	}
	return solver, nil
}

func (solver *loopSolver) addEdge(first, second int, firstDir, secondDir direction) {
	edge := len(solver.edges)
	solver.edges = append(solver.edges, loopEdge{first: first, second: second})
	solver.edgeAt[first][firstDir] = edge
	solver.edgeAt[second][secondDir] = edge
}

func (solver *loopSolver) setEdge(edge int, value int8, queue *[]int) bool {
	if solver.edgeState[edge] == value {
		return true
	}
	if solver.edgeState[edge] != -1 {
		return false
	}
	if value == 1 {
		link := solver.edges[edge]
		firstRoot, secondRoot := solver.find(link.first), solver.find(link.second)
		if firstRoot == secondRoot {
			if solver.selected+1 != len(solver.active) || solver.size[firstRoot] != len(solver.active) {
				return false
			}
			solver.closed = true
			solver.unionLog = append(solver.unionLog, unionChange{})
		} else {
			if solver.size[firstRoot] < solver.size[secondRoot] {
				firstRoot, secondRoot = secondRoot, firstRoot
			}
			solver.unionLog = append(solver.unionLog, unionChange{
				child: secondRoot, parent: firstRoot, parentSize: solver.size[firstRoot], wasUnion: true,
			})
			solver.parent[secondRoot] = firstRoot
			solver.size[firstRoot] += solver.size[secondRoot]
		}
		solver.selected++
	}
	solver.edgeLog = append(solver.edgeLog, edge)
	solver.edgeState[edge] = value
	if queue != nil {
		link := solver.edges[edge]
		*queue = append(*queue, link.first, link.second)
	}
	return true
}

func (solver *loopSolver) find(id int) int {
	for solver.parent[id] != id {
		id = solver.parent[id]
	}
	return id
}

func (solver *loopSolver) propagate(queue []int) bool {
	queued := make([]bool, len(solver.parent))
	for _, id := range queue {
		queued[id] = true
	}
	for head := 0; head < len(queue); head++ {
		id := queue[head]
		queued[id] = false
		if solver.closed {
			return true
		}
		selected, unknown := 0, make([]int, 0, 4)
		for _, edge := range solver.edgeAt[id] {
			if edge < 0 {
				continue
			}
			switch solver.edgeState[edge] {
			case 1:
				selected++
			case -1:
				unknown = append(unknown, edge)
			}
		}
		needed := 2 - selected
		if needed < 0 || needed > len(unknown) {
			return false
		}
		switch {
		case needed == 0:
			for _, edge := range unknown {
				if !solver.setEdge(edge, 0, nil) {
					return false
				}
				queue = solver.enqueueEdgeEndpoints(queue, queued, edge)
			}
		case needed == len(unknown):
			for _, edge := range unknown {
				if !solver.setEdge(edge, 1, nil) {
					return false
				}
				queue = solver.enqueueEdgeEndpoints(queue, queued, edge)
			}
		}
	}
	return true
}

func (solver *loopSolver) enqueueEdgeEndpoints(queue []int, queued []bool, edge int) []int {
	link := solver.edges[edge]
	if !queued[link.first] {
		queue = append(queue, link.first)
		queued[link.first] = true
	}
	if !queued[link.second] {
		queue = append(queue, link.second)
		queued[link.second] = true
	}
	return queue
}

func (solver *loopSolver) search(queue []int) bool {
	if !solver.propagate(queue) {
		return false
	}
	if solver.closed {
		return true
	}

	branchEdge, bestOptions := -1, 7
	for _, id := range solver.active {
		selected, unknown := 0, make([]int, 0, 4)
		for _, edge := range solver.edgeAt[id] {
			if edge < 0 {
				continue
			}
			switch solver.edgeState[edge] {
			case 1:
				selected++
			case -1:
				unknown = append(unknown, edge)
			}
		}
		needed := 2 - selected
		options := combinations(len(unknown), needed)
		if options > 1 && options < bestOptions {
			branchEdge = unknown[0]
			bestOptions = options
		}
	}
	if branchEdge < 0 {
		return false
	}

	for _, value := range []int8{1, 0} {
		edgeLogSize, unionLogSize := len(solver.edgeLog), len(solver.unionLog)
		selected, closed := solver.selected, solver.closed
		next := make([]int, 0, 8)
		if solver.setEdge(branchEdge, value, &next) && solver.search(next) {
			return true
		}
		solver.rollback(edgeLogSize, unionLogSize, selected, closed)
	}
	return false
}

func combinations(total, choose int) int {
	if choose < 0 || choose > total {
		return 0
	}
	if choose > total-choose {
		choose = total - choose
	}
	result := 1
	for i := 1; i <= choose; i++ {
		result = result * (total - choose + i) / i
	}
	return result
}

func (solver *loopSolver) rollback(edgeLogSize, unionLogSize, selected int, closed bool) {
	for i := len(solver.edgeLog) - 1; i >= edgeLogSize; i-- {
		solver.edgeState[solver.edgeLog[i]] = -1
	}
	solver.edgeLog = solver.edgeLog[:edgeLogSize]
	for i := len(solver.unionLog) - 1; i >= unionLogSize; i-- {
		change := solver.unionLog[i]
		if change.wasUnion {
			solver.parent[change.child] = change.child
			solver.size[change.parent] = change.parentSize
		}
	}
	solver.unionLog = solver.unionLog[:unionLogSize]
	solver.selected = selected
	solver.closed = closed
}

func printTimeForSolution(solver *loopSolver) (string, error) {
	total := new(big.Int)
	for _, id := range solver.active {
		connections := make([]direction, 0, 2)
		for dir, edge := range solver.edgeAt[id] {
			if edge >= 0 && solver.edgeState[edge] == 1 {
				connections = append(connections, direction(dir))
			}
		}
		if len(connections) != 2 {
			return "", fmt.Errorf("repaired tile at row %d, column %d has %d connections", id/solver.width+1, id%solver.width+1, len(connections))
		}
		shape := shapeForConnections(connections[0], connections[1])
		base := printTime[shape]
		factor := 1 + id/solver.width + 1000*(id%solver.width)
		total.Add(total, new(big.Int).Mul(big.NewInt(int64(base)), big.NewInt(int64(factor))))
	}
	return total.String(), nil
}

func shapeForConnections(first, second direction) byte {
	for shape, directions := range tileConnections {
		if directions[0] == first && directions[1] == second ||
			directions[0] == second && directions[1] == first {
			return shape
		}
	}
	return 0
}
