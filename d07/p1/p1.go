//	Copyright (c) Miloš Rackov 2026
//	Distributed under the Boost Software License, Version 1.0.
//	(See accompanying file LICENSE or copy at
//	https://www.boost.org/LICENSE_1_0.txt)

package p1

import (
	"fmt"
	"image"
	"regexp"
	"strconv"
)

type rule struct {
	kind string // "at", "from", "between"
	pt   image.Point
	a, b string
}

var (
	reAt      = regexp.MustCompile(`^([A-Z]+) is at (-?\d+),(-?\d+)$`)
	reFrom    = regexp.MustCompile(`^([A-Z]+) is ([-+]?\d+),([-+]?\d+) from ([A-Z]+)$`)
	reBetween = regexp.MustCompile(`^([A-Z]+) is between ([A-Z]+) and ([A-Z]+)$`)
)

func point(x, y string) image.Point {
	px, err := strconv.Atoi(x)
	if err != nil {
		panic(err)
	}
	py, err := strconv.Atoi(y)
	if err != nil {
		panic(err)
	}
	return image.Pt(px, py)
}

func parse(input []string) map[string]rule {
	rules := make(map[string]rule, len(input))
	for _, line := range input {
		switch {
		case reAt.MatchString(line):
			m := reAt.FindStringSubmatch(line)
			rules[m[1]] = rule{kind: "at", pt: point(m[2], m[3])}
		case reFrom.MatchString(line):
			m := reFrom.FindStringSubmatch(line)
			rules[m[1]] = rule{kind: "from", pt: point(m[2], m[3]), a: m[4]}
		case reBetween.MatchString(line):
			m := reBetween.FindStringSubmatch(line)
			rules[m[1]] = rule{kind: "between", a: m[2], b: m[3]}
		}
	}
	return rules
}

func resolve(name string, rules map[string]rule, known map[string]image.Point) image.Point {
	if p, ok := known[name]; ok {
		return p
	}
	r, ok := rules[name]
	if !ok {
		panic("unknown location " + name)
	}
	var p image.Point
	switch r.kind {
	case "at":
		p = r.pt
	case "from":
		p = resolve(r.a, rules, known).Add(r.pt)
	case "between":
		p = resolve(r.a, rules, known).Add(resolve(r.b, rules, known)).Div(2)
	}
	known[name] = p
	return p
}

func P1(input []string) string {
	p := resolve("SHOVEL", parse(input), map[string]image.Point{})
	return fmt.Sprintf("%d,%d", p.X, p.Y)
}
