//	Copyright (c) Miloš Rackov 2026
//	Distributed under the Boost Software License, Version 1.0.
//	(See accompanying file LICENSE or copy at
//	https://www.boost.org/LICENSE_1_0.txt)

package p1

import "strconv"

func P1(input []string) string {
	count := 0
	for i, l := range input {
		for j, c := range l {
			if c == '#' {
				for k := j + 1; k < len(l); k++ {
					if l[k] == '#' {
						size := k - j
						if i+size < len(input) {
							if input[i+size][j] == '#' &&
								input[i+size][k] == '#' {
								count++
							}
						}
					}
				}
			}
		}
	}
	return strconv.Itoa(count)
}
