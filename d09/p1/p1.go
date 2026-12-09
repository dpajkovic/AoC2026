//	Copyright (c) Miloš Rackov 2026
//	Distributed under the Boost Software License, Version 1.0.
//	(See accompanying file LICENSE or copy at
//	https://www.boost.org/LICENSE_1_0.txt)

package p1

import "strconv"

// Directions: up, right, down, left.
const (
	up = 1 << iota
	right
	down
	left
)

var (
	dr = [4]int{-1, 0, 1, 0}
	dc = [4]int{0, 1, 0, -1}
)

// Shape characters with their connection mask and base print time.
var shapes = []struct {
	ch   byte
	mask int
	cost int
}{
	{'|', up | down, 2},
	{'-', left | right, 3},
	{'F', down | right, 5},
	{'7', down | left, 7},
	{'L', up | right, 11},
	{'J', up | left, 13},
}

func P1(input []string) string {
	h := len(input)
	if h == 0 {
		return "0"
	}
	w := len(input[0])

	// cand[r][c] is a bitset of shape indices still possible for the tile.
	const all = 1<<6 - 1
	cand := make([][]int, h)
	for r := range cand {
		cand[r] = make([]int, w)
		for c := 0; c < w; c++ {
			switch ch := input[r][c]; ch {
			case '#':
				cand[r][c] = 0
			case '.':
				cand[r][c] = all
			default:
				for i, s := range shapes {
					if s.ch == ch {
						cand[r][c] = 1 << i
					}
				}
			}
		}
	}

	// canConnect: some candidate at (r,c) has an opening in direction d.
	// canNot: some candidate at (r,c) lacks an opening in direction d.
	// Out of bounds and obstructions behave as a tile with no openings.
	canConnect := func(r, c, d int) bool {
		if r < 0 || r >= h || c < 0 || c >= w {
			return false
		}
		for i, s := range shapes {
			if cand[r][c]&(1<<i) != 0 && s.mask&(1<<d) != 0 {
				return true
			}
		}
		return false
	}
	canNot := func(r, c, d int) bool {
		if r < 0 || r >= h || c < 0 || c >= w || cand[r][c] == 0 {
			return true
		}
		for i, s := range shapes {
			if cand[r][c]&(1<<i) != 0 && s.mask&(1<<d) == 0 {
				return true
			}
		}
		return false
	}

	// Propagate constraints until nothing changes.
	for changed := true; changed; {
		changed = false
		for r := 0; r < h; r++ {
			for c := 0; c < w; c++ {
				for i, s := range shapes {
					if cand[r][c]&(1<<i) == 0 {
						continue
					}
					ok := true
					for d := 0; d < 4 && ok; d++ {
						nr, nc := r+dr[d], c+dc[d]
						back := (d + 2) % 4
						if s.mask&(1<<d) != 0 {
							ok = canConnect(nr, nc, back)
						} else {
							ok = canNot(nr, nc, back)
						}
					}
					if !ok {
						cand[r][c] &^= 1 << i
						changed = true
					}
				}
			}
		}
	}

	total := 0
	for r := 0; r < h; r++ {
		for c := 0; c < w; c++ {
			for i, s := range shapes {
				if cand[r][c] == 1<<i {
					total += s.cost * (1 + r + 1000*c)
				}
			}
		}
	}
	return strconv.Itoa(total)
}
