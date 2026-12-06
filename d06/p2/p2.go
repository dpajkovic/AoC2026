//	Copyright (c) Miloš Rackov 2026
//	Distributed under the Boost Software License, Version 1.0.
//	(See accompanying file LICENSE or copy at
//	https://www.boost.org/LICENSE_1_0.txt)

package p2

import (
	"fmt"
	"image"

	"d06/grid"
)

// anchors are the required coordinates of lights 1, 2 and 3.
var anchors = [3]image.Point{image.Pt(47, 30), image.Pt(29, 59), image.Pt(56, 35)}

const target = 2026

func P2(input []string) string {
	return solve(input, anchors, target)
}

// solve unfolds the grid, flips/rotates/shifts it so that lights 1, 2 and 3
// land on the given anchors, and returns the coordinates of the target light
// as "x,y".
func solve(input []string, anchors [3]image.Point, target int) string {
	g := grid.Build(input)

	pos := map[int]image.Point{}
	for r, row := range g {
		for c, id := range row {
			pos[id] = image.Pt(c, r)
		}
	}

	// The 8 ways to rotate and flip a square grid.
	transforms := [8]func(image.Point) image.Point{
		func(p image.Point) image.Point { return image.Pt(p.X, p.Y) },
		func(p image.Point) image.Point { return image.Pt(-p.X, p.Y) },
		func(p image.Point) image.Point { return image.Pt(p.X, -p.Y) },
		func(p image.Point) image.Point { return image.Pt(-p.X, -p.Y) },
		func(p image.Point) image.Point { return image.Pt(p.Y, p.X) },
		func(p image.Point) image.Point { return image.Pt(-p.Y, p.X) },
		func(p image.Point) image.Point { return image.Pt(p.Y, -p.X) },
		func(p image.Point) image.Point { return image.Pt(-p.Y, -p.X) },
	}

	for _, t := range transforms {
		// Shift so that light 1 lands on its anchor, then check 2 and 3.
		offset := anchors[0].Sub(t(pos[1]))
		place := func(id int) image.Point { return t(pos[id]).Add(offset) }
		if place(2) == anchors[1] && place(3) == anchors[2] {
			res := place(target)
			return fmt.Sprintf("%d,%d", res.X, res.Y)
		}
	}
	panic("no orientation places lights 1, 2 and 3 on their anchors")
}
