package main

import (
	"container/heap"
	"fmt"
	"os"
	"strings"
)

const (
	North = iota
	South
	West
	East
)

const INF int64 = 1 << 62

var dr = [4]int{-1, 1, 0, 0}
var dc = [4]int{0, 0, -1, 1}
var opposite = [4]int{South, North, East, West}

type Room struct {
	Name      byte
	Recursive [][]byte
	Mundane   [][]byte
}

type Distances [4][4]int64

type Item struct {
	Node int
	Dist int64
}

type PriorityQueue []Item

func (pq PriorityQueue) Len() int {
	return len(pq)
}

func (pq PriorityQueue) Less(i, j int) bool {
	return pq[i].Dist < pq[j].Dist
}

func (pq PriorityQueue) Swap(i, j int) {
	pq[i], pq[j] = pq[j], pq[i]
}

func (pq *PriorityQueue) Push(x any) {
	*pq = append(*pq, x.(Item))
}

func (pq *PriorityQueue) Pop() any {
	old := *pq
	n := len(old)
	item := old[n-1]
	*pq = old[:n-1]
	return item
}

// Parse input.
func parseInput(input string) map[byte]Room {
	input = strings.ReplaceAll(input, "\r\n", "\n")
	lines := strings.Split(input, "\n")

	rooms := make(map[byte]Room)

	readGrid := func(pos *int) [][]byte {
		for *pos < len(lines) &&
			strings.TrimSpace(lines[*pos]) == "" {
			(*pos)++
		}

		var grid [][]byte

		for *pos < len(lines) &&
			strings.TrimSpace(lines[*pos]) != "" {
			grid = append(grid,
				[]byte(strings.TrimSpace(lines[*pos])))
			(*pos)++
		}

		return grid
	}

	for i := 0; i < len(lines); {
		header := strings.TrimSpace(lines[i])
		i++

		if header == "" {
			continue
		}

		q := strings.Index(header, "\"")
		if q < 0 || q+1 >= len(header) {
			panic("invalid room header: " + header)
		}

		name := header[q+1]

		recursive := readGrid(&i)
		mundane := readGrid(&i)

		if len(recursive) == 0 || len(mundane) == 0 {
			panic("missing grid: " + string(name))
		}

		rooms[name] = Room{
			Name:      name,
			Recursive: recursive,
			Mundane:   mundane,
		}
	}

	return rooms
}

// Calculate distances between the four doors
// of a mundane room using BFS.
func mundaneDistances(grid [][]byte) Distances {
	n := len(grid)
	mid := n / 2

	starts := [4][2]int{
		{0, mid},
		{n - 1, mid},
		{mid, 0},
		{mid, n - 1},
	}

	var result Distances

	for i := range result {
		for j := range result[i] {
			result[i][j] = -1
		}
	}

	for startDir, start := range starts {
		dist := make([]int, n*n)

		for i := range dist {
			dist[i] = -1
		}

		startID := start[0]*n + start[1]

		queue := []int{startID}
		dist[startID] = 0

		for head := 0; head < len(queue); head++ {
			id := queue[head]
			r, c := id/n, id%n

			for d := 0; d < 4; d++ {
				nr := r + dr[d]
				nc := c + dc[d]

				if nr < 0 || nr >= n ||
					nc < 0 || nc >= n {
					continue
				}

				if grid[nr][nc] == '#' {
					continue
				}

				nid := nr*n + nc

				if dist[nid] != -1 {
					continue
				}

				dist[nid] = dist[id] + 1
				queue = append(queue, nid)
			}
		}

		for endDir, end := range starts {
			d := dist[end[0]*n+end[1]]

			if d >= 0 {
				result[startDir][endDir] = int64(d)
			}
		}
	}

	return result
}

// Convert a boundary entrance into a graph node.
func boundaryNode(n, direction int) int {
	mid := n / 2

	var r, c int

	switch direction {
	case North:
		r, c = 0, mid
	case South:
		r, c = n-1, mid
	case West:
		r, c = mid, 0
	case East:
		r, c = mid, n-1
	}

	return (r*n+c)*4 + direction
}

// Dijkstra on a grid of recursive child rooms.
//
// Each child room contributes four graph nodes.
// Internal edges use previous-level distances.
// External edges connect adjacent room doorways.
func dijkstra(
	grid [][]byte,
	previous map[byte]Distances,
	start int,
) []int64 {
	n := len(grid)
	total := n * n * 4

	dist := make([]int64, total)

	for i := range dist {
		dist[i] = INF
	}

	dist[start] = 0

	pq := &PriorityQueue{
		{Node: start, Dist: 0},
	}
	heap.Init(pq)

	for pq.Len() > 0 {
		item := heap.Pop(pq).(Item)

		node := item.Node
		cost := item.Dist

		if cost != dist[node] {
			continue
		}

		cell := node / 4
		entry := node % 4

		r := cell / n
		c := cell % n

		// 1. Travel inside the current child room.
		roomDistances := previous[grid[r][c]]

		for exit := 0; exit < 4; exit++ {
			w := roomDistances[entry][exit]

			if w < 0 {
				continue
			}

			next := cell*4 + exit
			newCost := cost + w

			if newCost < dist[next] {
				dist[next] = newCost

				heap.Push(pq, Item{
					Node: next,
					Dist: newCost,
				})
			}
		}

		// 2. Cross into an adjacent child room.
		// Only the current doorway can be crossed.
		d := entry

		nr := r + dr[d]
		nc := c + dc[d]

		if nr >= 0 && nr < n &&
			nc >= 0 && nc < n {

			next := (nr*n+nc)*4 + opposite[d]
			newCost := cost + 1

			if newCost < dist[next] {
				dist[next] = newCost

				heap.Push(pq, Item{
					Node: next,
					Dist: newCost,
				})
			}
		}
	}

	return dist
}

// Calculate the four-door distance matrix
// for one recursive room.
func recursiveDistances(
	grid [][]byte,
	previous map[byte]Distances,
) Distances {
	n := len(grid)

	var result Distances

	for i := range result {
		for j := range result[i] {
			result[i][j] = -1
		}
	}

	for entry := 0; entry < 4; entry++ {
		start := boundaryNode(n, entry)

		dist := dijkstra(grid, previous, start)

		for exit := 0; exit < 4; exit++ {
			end := boundaryNode(n, exit)

			if dist[end] != INF {
				result[entry][exit] = dist[end]
			}
		}
	}

	return result
}

// Solve the complete puzzle.
func solve(rooms map[byte]Room) int64 {
	// Level 0: mundane rooms.
	previous := make(map[byte]Distances)

	for name, room := range rooms {
		previous[name] = mundaneDistances(room.Mundane)
	}

	// Eight recursive expansions plus final mundane deployment.
	for level := 0; level < 9; level++ {
		next := make(map[byte]Distances)

		for name, room := range rooms {
			next[name] = recursiveDistances(
				room.Recursive,
				previous,
			)
		}

		previous = next
	}

	return previous['T'][West][East]
}

func main() {
	input, err := os.ReadFile("input.txt")
	if err != nil {
		panic(err)
	}

	rooms := parseInput(string(input))

	fmt.Println(solve(rooms))
}
