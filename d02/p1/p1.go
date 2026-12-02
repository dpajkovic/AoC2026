//	Copyright (c) Miloš Rackov 2025
//	Distributed under the Boost Software License, Version 1.0.
//	(See accompanying file LICENSE or copy at
//	https://www.boost.org/LICENSE_1_0.txt)

package p1

import (
	"strconv"
)

func P1(input string) string {
	// r = 0, o = 1, y = 2, g = 3, b = 4, v = 5
	cols := make(map[rune]int)
	cols['r'] = 0
	cols['o'] = 1
	cols['y'] = 2
	cols['g'] = 3
	cols['b'] = 4
	cols['v'] = 5

	var stepsInt []int
	for _, r := range input {
		stepsInt = append(stepsInt, cols[r])
	}

	var dist int
	pos := 0
	for _, s := range stepsInt {
		newPos := s
		if s <= pos {
			s += 6
		}
		dist += s - pos
		pos = newPos
	}
	return strconv.Itoa(dist)
}
