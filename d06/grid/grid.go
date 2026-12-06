//	Copyright (c) Miloš Rackov 2026
//	Distributed under the Boost Software License, Version 1.0.
//	(See accompanying file LICENSE or copy at
//	https://www.boost.org/LICENSE_1_0.txt)

package grid

import (
	"math"
	"strconv"
	"strings"
)

// parse builds an undirected adjacency map from the instruction manual.
func parse(input []string) map[int]map[int]bool {
	adj := map[int]map[int]bool{}
	link := func(a, b int) {
		if adj[a] == nil {
			adj[a] = map[int]bool{}
		}
		adj[a][b] = true
	}
	for _, line := range input {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		left, right, _ := strings.Cut(line, "-")
		a, err := strconv.Atoi(left)
		if err != nil {
			panic(err)
		}
		if adj[a] == nil {
			adj[a] = map[int]bool{}
		}
		for s := range strings.SplitSeq(right, ",") {
			b, err := strconv.Atoi(s)
			if err != nil {
				panic(err)
			}
			link(a, b)
			link(b, a)
		}
	}
	return adj
}

// unplaced returns the neighbours of id that are not yet on the grid,
// optionally restricted to those with fewer than maxDeg neighbours.
func unplaced(adj map[int]map[int]bool, placed map[int]bool, id, maxDeg int) []int {
	var out []int
	for n := range adj[id] {
		if !placed[n] && len(adj[n]) < maxDeg {
			out = append(out, n)
		}
	}
	return out
}

// Build unfolds the wires of the instruction manual into an n×n grid of light
// IDs. The orientation is arbitrary: the corner it starts from, and which way
// is "right", are chosen deterministically but have no meaning.
func Build(input []string) [][]int {
	adj := parse(input)

	n := int(math.Round(math.Sqrt(float64(len(adj)))))
	if n*n != len(adj) || n < 3 {
		panic("lights do not form a square grid of at least 3x3")
	}

	// A corner is the only kind of light with exactly two neighbours.
	corner := -1
	for id, ns := range adj {
		if len(ns) == 2 {
			corner = id
			break
		}
	}

	grid := make([][]int, n)
	for r := range grid {
		grid[r] = make([]int, n)
	}
	placed := map[int]bool{corner: true}
	grid[0][0] = corner

	// Top row: from each cell step to the unplaced neighbour on the border
	// (fewer than 4 neighbours), which excludes the interior cell below.
	for c := 1; c < n; c++ {
		next := unplaced(adj, placed, grid[0][c-1], 4)
		if len(next) != 1 && c > 1 || c == 1 && len(next) != 2 {
			panic("cannot walk the top row")
		}
		// At the corner both neighbours are border cells: either can be
		// "right", the other becomes "down". Pick the smaller ID for determinism.
		pick := next[0]
		for _, v := range next {
			pick = min(pick, v)
		}
		grid[0][c] = pick
		placed[pick] = true
	}

	// Every later row: the only unplaced neighbour of the cell above is the
	// cell below it.
	for r := 1; r < n; r++ {
		for c := range n {
			below := unplaced(adj, placed, grid[r-1][c], math.MaxInt)
			if len(below) != 1 {
				panic("cannot walk down from row " + strconv.Itoa(r-1))
			}
			grid[r][c] = below[0]
			placed[below[0]] = true
		}
	}

	return grid
}
