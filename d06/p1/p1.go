//	Copyright (c) Miloš Rackov 2026
//	Distributed under the Boost Software License, Version 1.0.
//	(See accompanying file LICENSE or copy at
//	https://www.boost.org/LICENSE_1_0.txt)

package p1

import (
	"strconv"

	"d06/grid"
)

func P1(input []string) string {
	g := grid.Build(input)
	mid := len(g) / 2
	return strconv.Itoa(g[mid][mid])
}
