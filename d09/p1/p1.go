//	Copyright (c) Miloš Rackov 2026
//	Distributed under the Boost Software License, Version 1.0.
//	(See accompanying file LICENSE or copy at
//	https://www.boost.org/LICENSE_1_0.txt)

package p1

import (
	"image"
	"image/color"
	"strconv"
)

// Directions: up, right, down, left. The bit of direction d is 1<<d.
const (
	up = 1 << iota
	right
	down
	left
)

var dirs = [4]image.Point{{0, -1}, {1, 0}, {0, 1}, {-1, 0}}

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
	if len(input) == 0 {
		return "0"
	}
	bounds := image.Rect(0, 0, len(input[0]), len(input))

	// cand holds, per tile, a bitset of shape indices still possible.
	// Obstructions are 0, and so is everything outside the bounds, because
	// GrayAt returns the zero value there.
	const all = 1<<6 - 1
	cand := image.NewGray(bounds)
	for p := range points(bounds) {
		switch ch := input[p.Y][p.X]; ch {
		case '#':
		case '.':
			cand.SetGray(p.X, p.Y, color.Gray{all})
		default:
			for i, s := range shapes {
				if s.ch == ch {
					cand.SetGray(p.X, p.Y, color.Gray{1 << i})
				}
			}
		}
	}

	// canConnect: some candidate at p has an opening in direction d.
	// canNot: some candidate at p lacks an opening in direction d.
	// Obstructions and out of bounds act as a tile with no openings.
	canConnect := func(p image.Point, d int) bool {
		c := cand.GrayAt(p.X, p.Y).Y
		for i, s := range shapes {
			if c&(1<<i) != 0 && s.mask&(1<<d) != 0 {
				return true
			}
		}
		return false
	}
	canNot := func(p image.Point, d int) bool {
		c := cand.GrayAt(p.X, p.Y).Y
		if c == 0 {
			return true
		}
		for i, s := range shapes {
			if c&(1<<i) != 0 && s.mask&(1<<d) == 0 {
				return true
			}
		}
		return false
	}

	// Propagate constraints until nothing changes.
	for changed := true; changed; {
		changed = false
		for p := range points(bounds) {
			c := cand.GrayAt(p.X, p.Y).Y
			for i, s := range shapes {
				if c&(1<<i) == 0 {
					continue
				}
				ok := true
				for d := 0; d < 4 && ok; d++ {
					n, back := p.Add(dirs[d]), (d+2)%4
					if s.mask&(1<<d) != 0 {
						ok = canConnect(n, back)
					} else {
						ok = canNot(n, back)
					}
				}
				if !ok {
					c &^= 1 << i
					cand.SetGray(p.X, p.Y, color.Gray{c})
					changed = true
				}
			}
		}
	}

	total := 0
	for p := range points(bounds) {
		c := cand.GrayAt(p.X, p.Y).Y
		for i, s := range shapes {
			if c == 1<<i {
				total += s.cost * (1 + p.Y + 1000*p.X)
			}
		}
	}
	return strconv.Itoa(total)
}

// points iterates over every point in r, row by row.
func points(r image.Rectangle) func(yield func(image.Point) bool) {
	return func(yield func(image.Point) bool) {
		for y := r.Min.Y; y < r.Max.Y; y++ {
			for x := r.Min.X; x < r.Max.X; x++ {
				if !yield(image.Pt(x, y)) {
					return
				}
			}
		}
	}
}
