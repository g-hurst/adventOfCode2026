package day06

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/hurstg02/adventOfCode2026/internal/parse"
	"github.com/hurstg02/adventOfCode2026/internal/solution"
)

type Solution struct{}

func init() { solution.Register(6, Solution{}) }

func parseConnections(input string) (map[int]map[int]struct{}, error) {
	out := make(map[int]map[int]struct{})
	for i, line := range parse.Lines(strings.TrimSpace(input)) {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		idStr, rest, ok := strings.Cut(line, "-")
		if !ok {
			return nil, fmt.Errorf("line %d: no dash in %q", i+1, line)
		}
		id, err := strconv.Atoi(strings.TrimSpace(idStr))
		if err != nil {
			return nil, fmt.Errorf("line %d: bad id %q: %w", i+1, idStr, err)
		}
		for _, f := range strings.Split(rest, ",") {
			n, err := strconv.Atoi(strings.TrimSpace(f))
			if err != nil {
				return nil, fmt.Errorf("line %d: bad neighbour %q: %w", i+1, f, err)
			}
			addLink(out, id, n)
		}
	}
	return out, nil
}

// addLink records a one-way link from -> to, creating from's set if needed.
func addLink(links map[int]map[int]struct{}, from, to int) {
	if links[from] == nil {
		links[from] = make(map[int]struct{})
	}
	links[from][to] = struct{}{}
}

func (Solution) Part1(input string) (string, error) {
	links, err := parseConnections(input)
	if err != nil {
		return "", fmt.Errorf("parsing connections: %w", err)
	}

	// fill the opposite direction of the links
	for id, neighbours := range links {
		for n := range neighbours {
			addLink(links, n, id)
		}
	}

	// remove all nodes with less than 4 connections until there are no more nodes to remove
	for len(links) > 1 {
		// collect the whole ring first, using degrees from the start of the pass
		var toRemove []int
		for id, neighbors := range links {
			if len(neighbors) < 4 {
				toRemove = append(toRemove, id)
			}
		}
		if len(toRemove) == 0 {
			break
		}
		for _, id := range toRemove {
			for n := range links[id] {
				delete(links[n], id)
			}
			delete(links, id)
		}
	}

	if len(links) != 1 {
		return "", fmt.Errorf("expected 1 node left, got %d", len(links))
	}
	for id := range links {
		return strconv.Itoa(id), nil
	}
	return "", fmt.Errorf("unexpectedly no nodes left")
}

// bfs returns the shortest-path distance (in hops) from start to every
// reachable node.
func bfs(links map[int]map[int]struct{}, start int) map[int]int {
	dist := map[int]int{start: 0}
	queue := []int{start}
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		for n := range links[cur] {
			if _, seen := dist[n]; !seen {
				dist[n] = dist[cur] + 1
				queue = append(queue, n)
			}
		}
	}
	return dist
}

// gridCoords lays the (undirected) square grid out as {row, col} for every
// node. Corner c0 is placed at (0,0) and a corner sharing an edge with it, c1,
// at (0, n-1). Since d0 = row+col and d1 = row+(n-1-col), solving gives col
// and row. The orientation is arbitrary but deterministic (lowest-ID corners).
func gridCoords(links map[int]map[int]struct{}) (map[int][2]int, error) {
	if len(links) == 1 {
		for id := range links {
			return map[int][2]int{id: {0, 0}}, nil
		}
	}

	c0 := -1
	var corners []int
	for id, neighbours := range links {
		if len(neighbours) == 2 {
			corners = append(corners, id)
			if c0 == -1 || id < c0 {
				c0 = id
			}
		}
	}
	if len(corners) != 4 {
		return nil, fmt.Errorf("expected 4 corners, found %d", len(corners))
	}

	d0 := bfs(links, c0)
	if len(d0) != len(links) {
		return nil, fmt.Errorf("grid is not connected: reached %d of %d nodes", len(d0), len(links))
	}

	// the two corners adjacent to c0 are at distance n-1; the opposite is 2(n-1)
	c1 := -1
	for _, c := range corners {
		if c == c0 {
			continue
		}
		if c1 == -1 || d0[c] < d0[c1] || (d0[c] == d0[c1] && c < c1) {
			c1 = c
		}
	}
	side := d0[c1] // n-1
	if (side+1)*(side+1) != len(links) {
		return nil, fmt.Errorf("%d nodes is not a %dx%d grid", len(links), side+1, side+1)
	}

	d1 := bfs(links, c1)
	coords := make(map[int][2]int, len(links))
	for id := range links {
		col := (d0[id] - d1[id] + side) / 2
		coords[id] = [2]int{d0[id] - col, col}
	}
	return coords, nil
}

func (Solution) Part2(input string) (string, error) {
	links, err := parseConnections(input)
	if err != nil {
		return "", fmt.Errorf("parsing connections: %w", err)
	}

	// fill the opposite direction of the links
	for id, neighbours := range links {
		for n := range neighbours {
			addLink(links, n, id)
		}
	}

	// the example grid is far too small to hold light 2026
	const target = 2026
	if _, ok := links[target]; !ok {
		return "", fmt.Errorf("%w: light %d is not in this input", solution.ErrSkipped, target)
	}
	return locate(links, [3][2]int{{47, 30}, {29, 59}, {56, 35}}, target)
}

// locate lays out the undirected grid, orients it so lights 1, 2 and 3 sit at
// known[0], known[1] and known[2], and returns light id's position as "x,y".
func locate(links map[int]map[int]struct{}, known [3][2]int, id int) (string, error) {
	coords, err := gridCoords(links)
	if err != nil {
		return "", fmt.Errorf("laying out grid: %w", err)
	}
	for _, anchor := range []int{1, 2, 3, id} {
		if _, ok := coords[anchor]; !ok {
			return "", fmt.Errorf("light %d is not in the grid", anchor)
		}
	}

	// world = M·grid + offset: light 1 fixes the offset, lights 2 and 3 pick M
	for _, m := range orientations {
		g1 := apply(m, coords[1])
		offset := [2]int{known[0][0] - g1[0], known[0][1] - g1[1]}
		place := func(light int) [2]int {
			p := apply(m, coords[light])
			return [2]int{p[0] + offset[0], p[1] + offset[1]}
		}
		if place(2) != known[1] || place(3) != known[2] {
			continue
		}
		p := place(id)
		return fmt.Sprintf("%d,%d", p[0], p[1]), nil
	}
	return "", fmt.Errorf("no rotation/flip puts lights 1, 2, 3 at %v", known)
}

// orientations are the 8 symmetries of a square grid: 4 rotations, then the
// same 4 mirrored.
var orientations = [8][2][2]int{
	{{1, 0}, {0, 1}}, {{0, -1}, {1, 0}}, {{-1, 0}, {0, -1}}, {{0, 1}, {-1, 0}},
	{{1, 0}, {0, -1}}, {{-1, 0}, {0, 1}}, {{0, 1}, {1, 0}}, {{0, -1}, {-1, 0}},
}

// apply returns m·g for a grid cell g = {row, col}.
func apply(m [2][2]int, g [2]int) [2]int {
	return [2]int{
		m[0][0]*g[0] + m[0][1]*g[1],
		m[1][0]*g[0] + m[1][1]*g[1],
	}
}
