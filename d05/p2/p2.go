//	Copyright (c) Miloš Rackov 2026
//	Distributed under the Boost Software License, Version 1.0.
//	(See accompanying file LICENSE or copy at
//	https://www.boost.org/LICENSE_1_0.txt)

package p2

import (
	"strconv"

	"d05/p1"
)

const maxDisplay = 9999

func P2(input string) string {
	buttons := p1.ParseButtons(input)

	seen := map[int]bool{0: true}
	queue := []int{0}
	for len(queue) > 0 {
		v := queue[0]
		queue = queue[1:]
		for _, b := range buttons {
			n := b(v)
			// A press that would exceed four digits does nothing.
			if n > maxDisplay || seen[n] {
				continue
			}
			seen[n] = true
			queue = append(queue, n)
		}
	}

	total := 0
	for v := range seen {
		total += v
	}
	return strconv.Itoa(total)
}
