//	Copyright (c) Miloš Rackov 2026
//	Distributed under the Boost Software License, Version 1.0.
//	(See accompanying file LICENSE or copy at
//	https://www.boost.org/LICENSE_1_0.txt)

package p2

import "strconv"

func P2(input []string) string {
	line := ""
	for _, l := range input {
		line += l
	}

	period := len(line)
	for p := 1; p < len(line); p++ {
		slot := make([]byte, p)
		ok := true
		for i := 0; i < len(line) && ok; i++ {
			c := line[i]
			if c == '?' {
				continue
			}
			if slot[i%p] == 0 {
				slot[i%p] = c
			} else if slot[i%p] != c {
				ok = false
			}
		}
		if ok {
			period = p
			break
		}
	}
	return strconv.Itoa(period)
}
