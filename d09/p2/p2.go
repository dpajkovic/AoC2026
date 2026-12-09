//	Copyright (c) Miloš Rackov 2026
//	Distributed under the Boost Software License, Version 1.0.
//	(See accompanying file LICENSE or copy at
//	https://www.boost.org/LICENSE_1_0.txt)

package p2

import (
	"image"
	"image/color"
	"math/bits"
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

// board holds, per tile, a bitset of shape indices still possible.
// Obstructions are 0, and so is everything outside the bounds, because
// GrayAt returns the zero value there.
type board struct {
	*image.Gray
	traces int // number of non-obstruction tiles
}

func (b board) at(p image.Point) uint8 { return b.GrayAt(p.X, p.Y).Y }

func (b board) set(p image.Point, c uint8) { b.SetGray(p.X, p.Y, color.Gray{c}) }

func (b board) clone() board {
	g := image.NewGray(b.Rect)
	copy(g.Pix, b.Pix)
	return board{g, b.traces}
}

// canConnect: some candidate at p has an opening in direction d.
func (b board) canConnect(p image.Point, d int) bool {
	c := b.at(p)
	for i, s := range shapes {
		if c&(1<<i) != 0 && s.mask&(1<<d) != 0 {
			return true
		}
	}
	return false
}

// canNot: some candidate at p lacks an opening in direction d.
// Obstructions and out of bounds act as a tile with no openings.
func (b board) canNot(p image.Point, d int) bool {
	c := b.at(p)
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

// propagate prunes candidates starting from the queued tiles until nothing
// changes. It reports false if some tile is left without any candidate.
func (b board) propagate(queue []image.Point) bool {
	for len(queue) > 0 {
		p := queue[len(queue)-1]
		queue = queue[:len(queue)-1]
		c := b.at(p)
		if c == 0 {
			continue
		}
		old := c
		for i, s := range shapes {
			if c&(1<<i) == 0 {
				continue
			}
			ok := true
			for d := 0; d < 4 && ok; d++ {
				n, back := p.Add(dirs[d]), (d+2)%4
				if s.mask&(1<<d) != 0 {
					ok = b.canConnect(n, back)
				} else {
					ok = b.canNot(n, back)
				}
			}
			if !ok {
				c &^= 1 << i
			}
		}
		if c == old {
			continue
		}
		if c == 0 {
			return false
		}
		b.set(p, c)
		for _, d := range dirs {
			queue = append(queue, p.Add(d))
		}
	}
	return true
}

// shapeMask returns the connection mask of a tile with a single candidate.
func shapeMask(c uint8) int { return shapes[bits.TrailingZeros8(c)].mask }

// walk follows the traces from p leaving through direction d over tiles whose
// shape is already decided. It returns the number of tiles visited and
// whether it came back to start.
func (b board) walk(start image.Point, d int, seen map[image.Point]bool) (int, bool) {
	n := 0
	p := start
	for {
		p = p.Add(dirs[d])
		n++
		if p == start {
			return n, true
		}
		c := b.at(p)
		if bits.OnesCount8(c) != 1 {
			return n, false
		}
		seen[p] = true
		d = bits.TrailingZeros(uint(shapeMask(c) &^ (1 << ((d + 2) % 4))))
	}
}

// hasShortLoop reports whether the decided tiles already close a loop that
// does not cover every trace on the board.
func (b board) hasShortLoop() bool {
	seen := make(map[image.Point]bool)
	for p := range points(b.Rect) {
		c := b.at(p)
		if seen[p] || bits.OnesCount8(c) != 1 {
			continue
		}
		seen[p] = true
		m := shapeMask(c)
		d1 := bits.TrailingZeros(uint(m))
		n, closed := b.walk(p, d1, seen)
		if closed {
			if n < b.traces {
				return true
			}
			continue
		}
		b.walk(p, bits.TrailingZeros(uint(m&^(1<<d1))), seen)
	}
	return false
}

// solve decides every tile so that all traces form a single loop.
func (b board) solve() (board, bool) {
	if b.hasShortLoop() {
		return b, false
	}
	// Pick the undecided tile with the fewest candidates.
	var best image.Point
	bestN := 7
	for p := range points(b.Rect) {
		if n := bits.OnesCount8(b.at(p)); n > 1 && n < bestN {
			best, bestN = p, n
		}
	}
	if bestN == 7 {
		return b, true
	}
	c := b.at(best)
	for i := range shapes {
		if c&(1<<i) == 0 {
			continue
		}
		next := b.clone()
		next.set(best, 1<<i)
		queue := make([]image.Point, 0, 4)
		for _, d := range dirs {
			queue = append(queue, best.Add(d))
		}
		if !next.propagate(queue) {
			continue
		}
		if res, ok := next.solve(); ok {
			return res, true
		}
	}
	return b, false
}

func P2(input []string) string {
	if len(input) == 0 {
		return "0"
	}
	bounds := image.Rect(0, 0, len(input[0]), len(input))
	b := board{Gray: image.NewGray(bounds)}
	const all = 1<<6 - 1
	for p := range points(bounds) {
		switch ch := input[p.Y][p.X]; ch {
		case '#':
		case '.':
			b.set(p, all)
			b.traces++
		default:
			for i, s := range shapes {
				if s.ch == ch {
					b.set(p, 1<<i)
				}
			}
			b.traces++
		}
	}

	queue := make([]image.Point, 0, bounds.Dx()*bounds.Dy())
	for p := range points(bounds) {
		queue = append(queue, p)
	}
	if !b.propagate(queue) {
		panic("no solution")
	}
	b, ok := b.solve()
	if !ok {
		panic("no solution")
	}

	total := 0
	for p := range points(bounds) {
		c := b.at(p)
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
