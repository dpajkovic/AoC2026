//	Copyright (c) Miloš Rackov 2026
//	Distributed under the Boost Software License, Version 1.0.
//	(See accompanying file LICENSE or copy at
//	https://www.boost.org/LICENSE_1_0.txt)

package p2

import (
	"fmt"
	"image"
	"math/big"
	"regexp"
	"strconv"
)

type rule struct {
	name string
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

func parse(input []string) []rule {
	var rules []rule
	for _, line := range input {
		switch {
		case reAt.MatchString(line):
			m := reAt.FindStringSubmatch(line)
			rules = append(rules, rule{name: m[1], kind: "at", pt: point(m[2], m[3])})
		case reFrom.MatchString(line):
			m := reFrom.FindStringSubmatch(line)
			rules = append(rules, rule{name: m[1], kind: "from", pt: point(m[2], m[3]), a: m[4]})
		case reBetween.MatchString(line):
			m := reBetween.FindStringSubmatch(line)
			rules = append(rules, rule{name: m[1], kind: "between", a: m[2], b: m[3]})
		}
	}
	return rules
}

// equation is sum(coef[name]*name) = c for one axis.
type equation struct {
	coef map[string]*big.Rat
	c    *big.Rat
}

// equations turns the rules into linear equations for one axis (0 = X, 1 = Y).
func equations(rules []rule, axis int) []equation {
	val := func(p image.Point) int64 {
		if axis == 0 {
			return int64(p.X)
		}
		return int64(p.Y)
	}
	var eqs []equation
	add := func(c int64, terms ...any) {
		e := equation{coef: map[string]*big.Rat{}, c: big.NewRat(c, 1)}
		for i := 0; i < len(terms); i += 2 {
			name, k := terms[i].(string), int64(terms[i+1].(int))
			if cur, ok := e.coef[name]; ok {
				cur.Add(cur, big.NewRat(k, 1))
			} else {
				e.coef[name] = big.NewRat(k, 1)
			}
		}
		eqs = append(eqs, e)
	}
	for _, r := range rules {
		switch r.kind {
		case "at":
			add(val(r.pt), r.name, 1)
		case "from":
			add(val(r.pt), r.name, 1, r.a, -1)
		case "between":
			add(0, r.name, 2, r.a, -1, r.b, -1)
		}
	}
	return eqs
}

// eliminate performs Gauss-Jordan elimination and returns, for every
// variable that is uniquely determined, its value.
func eliminate(eqs []equation) map[string]*big.Rat {
	type row struct {
		pivot string
		equation
	}
	var rows []*row
	reduce := func(e equation, r *row) {
		f := e.coef[r.pivot]
		if f == nil {
			return
		}
		f = new(big.Rat).Set(f)
		for k, x := range r.coef {
			cur, ok := e.coef[k]
			if !ok {
				cur = new(big.Rat)
				e.coef[k] = cur
			}
			cur.Sub(cur, new(big.Rat).Mul(f, x))
			if cur.Sign() == 0 {
				delete(e.coef, k)
			}
		}
		e.c.Sub(e.c, new(big.Rat).Mul(f, r.c))
	}
	for _, e := range eqs {
		for _, r := range rows {
			reduce(e, r)
		}
		for k, x := range e.coef {
			if x.Sign() == 0 {
				delete(e.coef, k)
			}
		}
		if len(e.coef) == 0 {
			continue
		}
		var pivot string
		for k := range e.coef {
			pivot = k
			break
		}
		inv := new(big.Rat).Inv(e.coef[pivot])
		for _, x := range e.coef {
			x.Mul(x, inv)
		}
		e.c.Mul(e.c, inv)
		nr := &row{pivot: pivot, equation: e}
		for _, r := range rows {
			reduce(r.equation, nr)
		}
		rows = append(rows, nr)
	}
	out := map[string]*big.Rat{}
	for _, r := range rows {
		if len(r.coef) == 1 {
			out[r.pivot] = r.c
		}
	}
	return out
}

func P2(input []string) string {
	rules := parse(input)
	var p image.Point
	for axis := range 2 {
		v, ok := eliminate(equations(rules, axis))["X"]
		if !ok || !v.IsInt() {
			panic("X cannot be resolved")
		}
		n := int(v.Num().Int64())
		if axis == 0 {
			p.X = n
		} else {
			p.Y = n
		}
	}
	return fmt.Sprintf("%d,%d", p.X, p.Y)
}
