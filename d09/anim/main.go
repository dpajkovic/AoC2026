//	Copyright (c) Miloš Rackov 2026
//	Distributed under the Boost Software License, Version 1.0.
//	(See accompanying file LICENSE or copy at
//	https://www.boost.org/LICENSE_1_0.txt)

// Command anim renders one GIF of the Day 09 solvers running on the real
// puzzle input: part 1 followed by part 2.
//
// Run from the d09 directory: go run ./anim
package main

import (
	"bufio"
	"flag"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/gif"
	"math/bits"
	"os"
)

const (
	up = 1 << iota
	right
	down
	left
)

var dirs = [4]image.Point{{0, -1}, {1, 0}, {0, 1}, {-1, 0}}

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

// ---------------------------------------------------------------- solver

type board struct {
	*image.Gray
	traces int
}

func (b board) at(p image.Point) uint8     { return b.GrayAt(p.X, p.Y).Y }
func (b board) set(p image.Point, c uint8) { b.SetGray(p.X, p.Y, color.Gray{c}) }

func (b board) clone() board {
	g := image.NewGray(b.Rect)
	copy(g.Pix, b.Pix)
	return board{g, b.traces}
}

func (b board) canConnect(p image.Point, d int) bool {
	c := b.at(p)
	for i, s := range shapes {
		if c&(1<<i) != 0 && s.mask&(1<<d) != 0 {
			return true
		}
	}
	return false
}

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

// prune removes the candidates of p that contradict its neighbours and
// returns the new candidate set.
func (b board) prune(p image.Point) uint8 {
	c := b.at(p)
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
	return c
}

func (b board) propagate(queue []image.Point) bool {
	for len(queue) > 0 {
		p := queue[len(queue)-1]
		queue = queue[:len(queue)-1]
		old := b.at(p)
		if old == 0 {
			continue
		}
		c := b.prune(p)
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

func shapeMask(c uint8) int { return shapes[bits.TrailingZeros8(c)].mask }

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

// solve is the part 2 search; frame is called with every board state worth
// showing: after each accepted guess and after each backtrack.
func (b board) solve(frame func(board)) (board, bool) {
	if b.hasShortLoop() {
		return b, false
	}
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
		frame(next)
		if res, ok := next.solve(frame); ok {
			return res, true
		}
		frame(b)
	}
	return b, false
}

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

func score(b board) int {
	total := 0
	for p := range points(b.Rect) {
		c := b.at(p)
		for i, s := range shapes {
			if c == 1<<i {
				total += s.cost * (1 + p.Y + 1000*p.X)
			}
		}
	}
	return total
}

// -------------------------------------------------------------- rendering

// Palette indices.
const (
	colBG = iota
	colRock
	colUnknown
	colGiven
	colP1
	colP1New
	colP2
	colP2New
)

var palette = color.Palette{
	colBG:      color.RGBA{0x00, 0x00, 0x00, 255},
	colRock:    color.RGBA{0x6b, 0x72, 0x80, 255},
	colUnknown: color.RGBA{0x33, 0x38, 0x42, 255},
	colGiven:   color.RGBA{0xe8, 0xea, 0xed, 255}, // white
	colP1:      color.RGBA{0x00, 0xc8, 0xff, 255}, // cyan
	colP1New:   color.RGBA{0xff, 0xee, 0x00, 255}, // yellow flash
	colP2:      color.RGBA{0xff, 0x2e, 0x88, 255}, // hot pink
	colP2New:   color.RGBA{0xff, 0xee, 0x00, 255}, // yellow flash
}

const cell = 7 // pixels per tile; pipes are 3px wide, centred

// tile is what one cell looks like in one frame.
type tile struct {
	shape int  // index into shapes, -1 if undecided, -2 for obstruction
	col   int8 // palette index of the pipe
}

type frameState []tile

func render(w, h int, st frameState) *image.Paletted {
	img := image.NewPaletted(image.Rect(0, 0, w*cell, h*cell), palette)
	fill := func(x0, y0, x1, y1 int, c uint8) { // inclusive
		for y := y0; y <= y1; y++ {
			for x := x0; x <= x1; x++ {
				img.Pix[y*img.Stride+x] = c
			}
		}
	}
	const m = cell / 2
	for y := range h {
		for x := range w {
			t := st[y*w+x]
			ox, oy := x*cell, y*cell
			switch {
			case t.shape == -2:
				fill(ox+1, oy+1, ox+cell-2, oy+cell-2, colRock)
			case t.shape == -1:
				fill(ox+m, oy+m, ox+m, oy+m, colUnknown)
			default:
				c := uint8(t.col)
				mask := shapes[t.shape].mask
				fill(ox+m-1, oy+m-1, ox+m+1, oy+m+1, c)
				if mask&up != 0 {
					fill(ox+m-1, oy, ox+m+1, oy+m, c)
				}
				if mask&down != 0 {
					fill(ox+m-1, oy+m, ox+m+1, oy+cell-1, c)
				}
				if mask&left != 0 {
					fill(ox, oy+m-1, ox+m, oy+m+1, c)
				}
				if mask&right != 0 {
					fill(ox+m, oy+m-1, ox+cell-1, oy+m+1, c)
				}
			}
		}
	}
	return img
}

// writeGIF stores frames as bounding-box deltas against the previous frame.
func writeGIF(path string, w, h int, frames []*image.Paletted, delays []int) error {
	g := &gif.GIF{LoopCount: 0}
	canvas := image.NewPaletted(image.Rect(0, 0, w*cell, h*cell), palette)
	for i, f := range frames {
		sub := f
		if i > 0 {
			r := diffRect(canvas, f)
			if r.Empty() {
				// Nothing changed: extend the previous frame's delay.
				g.Delay[len(g.Delay)-1] += delays[i]
				continue
			}
			sub = f.SubImage(r).(*image.Paletted)
			sub = clonePaletted(sub)
		}
		draw.Draw(canvas, sub.Rect, sub, sub.Rect.Min, draw.Src)
		g.Image = append(g.Image, sub)
		g.Delay = append(g.Delay, delays[i])
		g.Disposal = append(g.Disposal, gif.DisposalNone)
	}
	out, err := os.Create(path)
	if err != nil {
		return err
	}
	defer out.Close()
	bw := bufio.NewWriter(out)
	if err := gif.EncodeAll(bw, g); err != nil {
		return err
	}
	return bw.Flush()
}

func clonePaletted(p *image.Paletted) *image.Paletted {
	q := image.NewPaletted(p.Rect, p.Palette)
	draw.Draw(q, q.Rect, p, p.Rect.Min, draw.Src)
	return q
}

func diffRect(a, b *image.Paletted) image.Rectangle {
	r := image.Rectangle{Min: b.Rect.Max, Max: b.Rect.Min}
	for y := b.Rect.Min.Y; y < b.Rect.Max.Y; y++ {
		for x := b.Rect.Min.X; x < b.Rect.Max.X; x++ {
			if a.ColorIndexAt(x, y) != b.ColorIndexAt(x, y) {
				r.Min.X, r.Min.Y = min(r.Min.X, x), min(r.Min.Y, y)
				r.Max.X, r.Max.Y = max(r.Max.X, x+1), max(r.Max.Y, y+1)
			}
		}
	}
	if r.Min.X > r.Max.X {
		return image.Rectangle{}
	}
	return r
}

// ------------------------------------------------------------------- main

func main() {
	inPath := flag.String("in", "input.txt", "puzzle input")
	out := flag.String("out", "d09.gif", "output (part 1 followed by part 2)")
	maxFrames := flag.Int("max", 400, "maximum frames in the part 2 animation")
	flag.Parse()

	f, err := os.Open(*inPath)
	if err != nil {
		panic(err)
	}
	var input []string
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		input = append(input, sc.Text())
	}
	f.Close()
	w, h := len(input[0]), len(input)
	bounds := image.Rect(0, 0, w, h)

	b := board{Gray: image.NewGray(bounds)}
	// phase[i] is the colour a tile gets when first decided.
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

	// colour[i] remembers the palette colour of tile i once decided.
	colour := make([]int8, w*h)
	for i := range colour {
		colour[i] = colGiven
	}
	prev := make([]bool, w*h) // decided in the previous frame?
	snapshot := func(b board, base int8, fresh int8) frameState {
		st := make(frameState, w*h)
		for p := range points(bounds) {
			i := p.Y*w + p.X
			c := b.at(p)
			switch {
			case c == 0:
				st[i] = tile{-2, 0}
			case bits.OnesCount8(c) == 1:
				if colour[i] == 0 { // not yet assigned a phase colour
					colour[i] = base
				}
				col := colour[i]
				if !prev[i] && fresh != 0 && col == base {
					col = fresh
				}
				st[i] = tile{bits.TrailingZeros8(c), col}
			default:
				st[i] = tile{-1, 0}
			}
		}
		for p := range points(bounds) {
			i := p.Y*w + p.X
			prev[i] = st[i].shape >= 0
		}
		return st
	}
	// Tiles decided by the input get colGiven; everything else starts
	// unassigned so each phase can claim what it decides.
	for p := range points(bounds) {
		if input[p.Y][p.X] == '.' {
			colour[p.Y*w+p.X] = 0
		}
	}

	var f1 []*image.Paletted
	var d1 []int
	add := func(dst *[]*image.Paletted, dl *[]int, st frameState, delay int) {
		*dst = append(*dst, render(w, h, st))
		*dl = append(*dl, delay)
	}

	// ---- part 1: sweep until nothing changes, one frame per sweep.
	add(&f1, &d1, snapshot(b, colP1, 0), 100)
	// Sweeps are fast, so show each row band of a sweep to see it travel.
	const bands = 4
	sweeps := 0
	for changed := true; changed; {
		changed = false
		sweeps++
		n := 0
		for p := range points(bounds) {
			c := b.at(p)
			nc := b.prune(p)
			if nc != c {
				b.set(p, nc)
				changed = true
			}
			if p.X == w-1 && (p.Y+1)%(h/bands) == 0 && changed {
				add(&f1, &d1, snapshot(b, colP1, colP1New), 12)
				n++
			}
		}
	}
	endP1 := snapshot(b, colP1, 0)
	add(&f1, &d1, endP1, 300)
	fmt.Println("part 1 sweeps:", sweeps, "frames:", len(f1), "score:", score(b))

	// ---- part 2: search.
	var raw []board
	raw = append(raw, b.clone())
	res, ok := b.clone().solve(func(s board) { raw = append(raw, s.clone()) })
	if !ok {
		panic("no solution")
	}
	raw = append(raw, res)
	fmt.Println("part 2 raw frames:", len(raw), "score:", score(res))

	// Thin out if there are too many frames, but always keep the last.
	step := 1
	if len(raw) > *maxFrames {
		step = (len(raw) + *maxFrames - 1) / *maxFrames
	}
	f2, d2 := &f1, &d1
	for i := range prev {
		prev[i] = endP1[i].shape >= 0
	}
	for i := 1; i < len(raw)-1; i += step {
		add(f2, d2, snapshot(raw[i], colP2, colP2New), 8)
	}
	last := snapshot(res, colP2, 0)
	add(f2, d2, last, 400)
	fmt.Println("total frames:", len(f1), "step:", step)
	if err := writeGIF(*out, w, h, f1, d1); err != nil {
		panic(err)
	}
}
