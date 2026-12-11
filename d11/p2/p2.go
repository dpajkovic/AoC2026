//	Copyright (c) Miloš Rackov 2026
//	Distributed under the Boost Software License, Version 1.0.
//	(See accompanying file LICENSE or copy at
//	https://www.boost.org/LICENSE_1_0.txt)

package p2

import (
	"regexp"
	"slices"
	"strconv"
)

// interval is an inclusive range [lo, hi] of integers.
type interval struct{ lo, hi int }

const inf = 1 << 60

// P2 runs the program backwards: starting from the set {2026}, each instruction
// (last to first) maps the set of acceptable outputs to the set of inputs that
// produce them. Sets are kept as lists of disjoint intervals.
func P2(input []string) string {
	reIf := regexp.MustCompile(`if acc ([<>]) (-?\d+)`)
	reAdd := regexp.MustCompile(`acc = acc \+ (-?\d+)`)
	reSub := regexp.MustCompile(`acc = (-?\d+) - acc`)

	set := []interval{{2026, 2026}}
	for i := len(input) - 1; i >= 0; i-- {
		instr := input[i]
		// Region where the instruction runs.
		cond := interval{-inf, inf}
		// Region where it doesn't (identity).
		var skip []interval
		if m := reIf.FindStringSubmatch(instr); m != nil {
			y, _ := strconv.Atoi(m[2])
			if m[1] == "<" {
				cond = interval{-inf, y - 1}
				skip = []interval{{y, inf}}
			} else {
				cond = interval{y + 1, inf}
				skip = []interval{{-inf, y}}
			}
		}

		var next []interval
		for _, s := range set {
			// Inputs that skip the instruction and are already in the set.
			for _, k := range skip {
				if iv, ok := intersect(s, k); ok {
					next = append(next, iv)
				}
			}
			// Inputs that run the instruction and land in the set.
			var pre interval
			if m := reAdd.FindStringSubmatch(instr); m != nil {
				c, _ := strconv.Atoi(m[1])
				pre = interval{s.lo - c, s.hi - c}
			} else if m := reSub.FindStringSubmatch(instr); m != nil {
				c, _ := strconv.Atoi(m[1])
				pre = interval{c - s.hi, c - s.lo}
			} else {
				continue
			}
			if iv, ok := intersect(pre, cond); ok {
				next = append(next, iv)
			}
		}
		set = merge(next)
	}

	total := 0
	for _, s := range set {
		total += s.hi - s.lo + 1
	}
	return strconv.Itoa(total)
}

func intersect(a, b interval) (interval, bool) {
	lo, hi := max(a.lo, b.lo), min(a.hi, b.hi)
	return interval{lo, hi}, lo <= hi
}

// merge sorts intervals and joins overlapping or adjacent ones.
func merge(iv []interval) []interval {
	slices.SortFunc(iv, func(a, b interval) int {
		if a.lo < b.lo {
			return -1
		}
		if a.lo > b.lo {
			return 1
		}
		return 0
	})
	var out []interval
	for _, x := range iv {
		if n := len(out); n > 0 && x.lo <= out[n-1].hi+1 {
			out[n-1].hi = max(out[n-1].hi, x.hi)
		} else {
			out = append(out, x)
		}
	}
	return out
}
