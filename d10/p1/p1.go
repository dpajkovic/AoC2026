//	Copyright (c) Miloš Rackov 2026
//	Distributed under the Boost Software License, Version 1.0.
//	(See accompanying file LICENSE or copy at
//	https://www.boost.org/LICENSE_1_0.txt)

package p1

import (
	"image"
	"image/color"
	"math"
	"strconv"
)

var dirs = [4]image.Point{{0, -1}, {1, 0}, {0, 1}, {-1, 0}}

func P1(input []string) string {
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

// solve returns the fewest moves to put every robot in its own shelter.
func solve(region []string) int {
	w := 0
	for _, l := range region {
		w = max(w, len(l))
	}
	bounds := image.Rect(0, 0, w, len(region))

	// walkable is 1 on paths, robots and shelters, 0 on crystals.
	walkable := image.NewGray(bounds)
	var robots, shelters []image.Point
	for y, l := range region {
		for x := 0; x < len(l); x++ {
			p := image.Pt(x, y)
			switch l[x] {
			case '#':
				continue
			case '@':
				robots = append(robots, p)
			case 'S':
				shelters = append(shelters, p)
			}
			walkable.SetGray(x, y, color.Gray{1})
		}
	}

	// Distance from each robot to each shelter, by BFS.
	const inf = math.MaxInt / 2
	cost := make([][]int, len(robots))
	for i, r := range robots {
		dist := map[image.Point]int{r: 0}
		queue := []image.Point{r}
		for len(queue) > 0 {
			p := queue[0]
			queue = queue[1:]
			for _, d := range dirs {
				n := p.Add(d)
				if !n.In(bounds) || walkable.GrayAt(n.X, n.Y).Y == 0 {
					continue
				}
				if _, seen := dist[n]; !seen {
					dist[n] = dist[p] + 1
					queue = append(queue, n)
				}
			}
		}
		cost[i] = make([]int, len(shelters))
		for j, s := range shelters {
			if d, ok := dist[s]; ok {
				cost[i][j] = d
			} else {
				cost[i][j] = inf
			}
		}
	}

	// Minimum cost assignment: dp over subsets of shelters used so far,
	// robots are assigned in order.
	dp := make([]int, 1<<len(shelters))
	for m := range dp {
		dp[m] = inf
	}
	dp[0] = 0
	for m := range dp {
		if dp[m] >= inf {
			continue
		}
		i := popcount(m)
		if i >= len(robots) {
			continue
		}
		for j := range shelters {
			if m&(1<<j) == 0 && cost[i][j] < inf {
				nm := m | 1<<j
				dp[nm] = min(dp[nm], dp[m]+cost[i][j])
			}
		}
	}
	best := inf
	for m, v := range dp {
		if popcount(m) == len(robots) {
			best = min(best, v)
		}
	}
	return best
}

func popcount(m int) int {
	n := 0
	for ; m != 0; m &= m - 1 {
		n++
	}
	return n
}
