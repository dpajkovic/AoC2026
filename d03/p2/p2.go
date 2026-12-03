//	Copyright (c) Miloš Rackov 2026
//	Distributed under the Boost Software License, Version 1.0.
//	(See accompanying file LICENSE or copy at
//	https://www.boost.org/LICENSE_1_0.txt)

package p2

import "strconv"

func P2(input []string) string {
	isTree := func(r, c int) bool {
		return r >= 0 && r < len(input) && c >= 0 && c < len(input[r]) && input[r][c] == '#'
	}
	count := 0
	for i, l := range input {
		for j, c := range l {
			if c != '#' {
				continue
			}
			for k, m := range input {
				for n := range m {
					if (k == i && n == j) || m[n] != '#' {
						continue
					}
					// Edge (i,j) -> (k,n); rotate it 90° to find the other two corners.
					dr, dc := k-i, n-j
					if isTree(k-dc, n+dr) && isTree(i-dc, j+dr) {
						count++
					}
				}
			}
		}
	}
	// Each square is found once per directed edge (4 times).
	return strconv.Itoa(count / 4)
}
