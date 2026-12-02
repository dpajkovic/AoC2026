//	Copyright (c) Miloš Rackov 2026
//	Distributed under the Boost Software License, Version 1.0.
//	(See accompanying file LICENSE or copy at
//	https://www.boost.org/LICENSE_1_0.txt)

package p2

import (
	"d02/p1"
	"strings"
)

func P2(input string) string {
	counts := make(map[rune]int)

	for _, r := range input {
		counts[r]++
	}

	var rearanged strings.Builder

	for _, l := range "rvbgyo" {
		rearanged.WriteString(strings.Repeat(string(l), counts[l]))
	}

	res := p1.P1(rearanged.String())
	return res
}
