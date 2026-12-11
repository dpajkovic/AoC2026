//	Copyright (c) Miloš Rackov 2026
//	Distributed under the Boost Software License, Version 1.0.
//	(See accompanying file LICENSE or copy at
//	https://www.boost.org/LICENSE_1_0.txt)

package p1

import (
	"regexp"
	"strconv"
)

func P1(input []string) string {
	acc := 2026
	reIf := regexp.MustCompile(`if acc ([<|>]) (-?\d+)`)
	reAdd := regexp.MustCompile(`acc = acc \+ (-?\d+)`)
	reSub := regexp.MustCompile(`acc = (-?\d+) - acc`)
	for _, instr := range input {
		m := reIf.FindAllStringSubmatchIndex(instr, -1)
		if m != nil {
			c, _ := strconv.Atoi(instr[m[0][4]:m[0][5]])
			if instr[m[0][2]:m[0][3]] == "<" {
				if acc >= c {
					continue
				}
			} else {
				if acc <= c {
					continue
				}
			}
		}
		m = reAdd.FindAllStringSubmatchIndex(instr, -1)
		if m != nil {
			c, _ := strconv.Atoi(instr[m[0][2]:m[0][3]])
			acc = acc + c
			continue
		}
		m = reSub.FindAllStringSubmatchIndex(instr, -1)
		if m != nil {
			c, _ := strconv.Atoi(instr[m[0][2]:m[0][3]])
			acc = c - acc
			continue
		}
	}
	return strconv.Itoa(acc)
}
