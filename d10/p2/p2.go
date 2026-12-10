//	Copyright (c) Miloš Rackov 2026
//	Distributed under the Boost Software License, Version 1.0.
//	(See accompanying file LICENSE or copy at
//	https://www.boost.org/LICENSE_1_0.txt)

package p2

import (
	"image"
	"image/color"
	"slices"
	"strconv"
)

var dirs = [4]image.Point{{0, -1}, {1, 0}, {0, 1}, {-1, 0}}

func P2(input []string) string {
	product := 1
	var region []string
	flush := func() {
		if len(region) > 0 {
			product *= solve(region)
			region = nil
		}
	}
	for _, l := range input {
		if l == "" {
			flush()
		} else {
			region = append(region, l)
		}
	}
	flush()
	return strconv.Itoa(product)
}

// solve returns the fewest broadcast moves that leave every robot on a shelter.
//
// Robots in different connected areas never interact, so each area is
// explored on its own into a small state graph (robots are interchangeable,
// a state is the sorted list of positions). The areas are then searched
// together with A*, using the largest remaining distance of any single area
// as the heuristic.
func solve(region []string) int {
	w := 0
	for _, l := range region {
		w = max(w, len(l))
	}
	bounds := image.Rect(0, 0, w, len(region))
	walkable := image.NewGray(bounds)
	shelter := image.NewGray(bounds)
	// area labels each tile with its connected area, 0 for crystals.
	area := image.NewGray16(bounds)
	var robots []image.Point
	for y, l := range region {
		for x := 0; x < len(l); x++ {
			switch l[x] {
			case '#':
				continue
			case '@':
				robots = append(robots, image.Pt(x, y))
			case 'S':
				shelter.SetGray(x, y, color.Gray{1})
			}
			walkable.SetGray(x, y, color.Gray{1})
		}
	}
	nAreas := 0
	for y := 0; y < bounds.Dy(); y++ {
		for x := 0; x < bounds.Dx(); x++ {
			if walkable.GrayAt(x, y).Y == 0 || area.Gray16At(x, y).Y != 0 {
				continue
			}
			nAreas++
			area.SetGray16(x, y, color.Gray16{uint16(nAreas)})
			stack := []image.Point{{x, y}}
			for len(stack) > 0 {
				p := stack[len(stack)-1]
				stack = stack[:len(stack)-1]
				for _, d := range dirs {
					n := p.Add(d)
					if n.In(bounds) && walkable.GrayAt(n.X, n.Y).Y != 0 && area.Gray16At(n.X, n.Y).Y == 0 {
						area.SetGray16(n.X, n.Y, color.Gray16{uint16(nAreas)})
						stack = append(stack, n)
					}
				}
			}
		}
	}
	groups := make([][]image.Point, nAreas+1)
	for _, r := range robots {
		a := area.Gray16At(r.X, r.Y).Y
		groups[a] = append(groups[a], r)
	}

	var graphs []*graph
	for _, g := range groups {
		if len(g) > 0 {
			graphs = append(graphs, explore(g, bounds, walkable, shelter))
		}
	}

	// A* over tuples of per-area state ids. The heuristic is consistent,
	// so each state is expanded once, from the bucket of its f value.
	key := func(ids []uint16) string {
		b := make([]byte, 2*len(ids))
		for i, id := range ids {
			b[2*i], b[2*i+1] = byte(id), byte(id>>8)
		}
		return string(b)
	}
	h := func(ids []uint16) int {
		m := 0
		for i, id := range ids {
			if r := graphs[i].rem[id]; r > m {
				m = r
			} else if r < 0 {
				return -1
			}
		}
		return m
	}
	start := make([]uint16, len(graphs))
	if h(start) < 0 {
		return 0
	}
	type node struct {
		ids []uint16
		g   int
	}
	best := map[string]int{key(start): 0}
	buckets := [][]node{{{start, 0}}}
	for f := 0; f < len(buckets); f++ {
		for k := 0; k < len(buckets[f]); k++ {
			n := buckets[f][k]
			if best[key(n.ids)] != n.g {
				continue
			}
			if h(n.ids) == 0 {
				return n.g
			}
			for d := range dirs {
				ids := make([]uint16, len(n.ids))
				for i, id := range n.ids {
					ids[i] = uint16(graphs[i].next[id][d])
				}
				hh := h(ids)
				if hh < 0 {
					continue
				}
				k := key(ids)
				if old, ok := best[k]; ok && old <= n.g+1 {
					continue
				}
				best[k] = n.g + 1
				nf := n.g + 1 + hh
				for len(buckets) <= nf {
					buckets = append(buckets, nil)
				}
				buckets[nf] = append(buckets[nf], node{ids, n.g + 1})
			}
		}
		buckets[f] = nil
	}
	return 0
}

// graph is the state graph of one connected area. State 0 is the start.
// next[s][d] is the state after broadcasting direction d, rem[s] the fewest
// instructions to reach a state with every robot on a shelter, -1 if none.
type graph struct {
	next [][4]int
	rem  []int
}

func explore(start []image.Point, bounds image.Rectangle, walkable, shelter *image.Gray) *graph {
	less := func(a, b image.Point) int {
		if a.Y != b.Y {
			return a.Y - b.Y
		}
		return a.X - b.X
	}
	key := func(s []image.Point) string {
		b := make([]byte, 0, 2*len(s))
		for _, p := range s {
			b = append(b, byte(p.X), byte(p.Y))
		}
		return string(b)
	}
	slices.SortFunc(start, less)
	ids := map[string]int{key(start): 0}
	states := [][]image.Point{start}
	g := &graph{}
	for i := 0; i < len(states); i++ {
		var nx [4]int
		for d, dir := range dirs {
			ns := step(states[i], dir, bounds, walkable)
			slices.SortFunc(ns, less)
			k := key(ns)
			id, ok := ids[k]
			if !ok {
				id = len(states)
				ids[k] = id
				states = append(states, ns)
			}
			nx[d] = id
		}
		g.next = append(g.next, nx)
	}

	// Reverse BFS from the states that have every robot on a shelter.
	rev := make([][]int, len(states))
	for s, nx := range g.next {
		for _, t := range nx {
			rev[t] = append(rev[t], s)
		}
	}
	g.rem = make([]int, len(states))
	var queue []int
	for s, ps := range states {
		g.rem[s] = -1
		ok := true
		for _, p := range ps {
			ok = ok && shelter.GrayAt(p.X, p.Y).Y != 0
		}
		if ok {
			g.rem[s] = 0
			queue = append(queue, s)
		}
	}
	for len(queue) > 0 {
		t := queue[0]
		queue = queue[1:]
		for _, s := range rev[t] {
			if g.rem[s] < 0 {
				g.rem[s] = g.rem[t] + 1
				queue = append(queue, s)
			}
		}
	}
	return g
}

// step moves every robot one tile in direction d if it can. A robot is
// blocked by a wall or by a robot that does not itself move.
func step(s []image.Point, d image.Point, bounds image.Rectangle, walkable *image.Gray) []image.Point {
	at := make(map[image.Point]int, len(s))
	for i, p := range s {
		at[p] = i
	}
	moves := make([]bool, len(s))
	for i, p := range s {
		n := p.Add(d)
		moves[i] = n.In(bounds) && walkable.GrayAt(n.X, n.Y).Y != 0
	}
	for changed := true; changed; {
		changed = false
		for i, p := range s {
			if !moves[i] {
				continue
			}
			if j, ok := at[p.Add(d)]; ok && !moves[j] {
				moves[i] = false
				changed = true
			}
		}
	}
	ns := make([]image.Point, len(s))
	for i, p := range s {
		if moves[i] {
			p = p.Add(d)
		}
		ns[i] = p
	}
	return ns
}
