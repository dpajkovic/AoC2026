//	Copyright (c) Miloš Rackov 2026
//	Distributed under the Boost Software License, Version 1.0.
//	(See accompanying file LICENSE or copy at
//	https://www.boost.org/LICENSE_1_0.txt)

package p1

import (
	"regexp"
	"strconv"
	"strings"
)

var (
	buttonRe  = regexp.MustCompile(`\[([^\]]+)\]`)
	appendRe  = regexp.MustCompile(`^(\d+)$`)
	mulRe     = regexp.MustCompile(`^\*(\d+)$`)
	divRe     = regexp.MustCompile(`^/(\d+)$`)
	replaceRe = regexp.MustCompile(`^(\d+)->(\d+)$`)
)

type button func(v int) int

func parseButton(label string) button {
	if m := appendRe.FindStringSubmatch(label); m != nil {
		return func(v int) int {
			if v == 0 {
				n, _ := strconv.Atoi(m[1])
				return n
			}
			n, _ := strconv.Atoi(strconv.Itoa(v) + m[1])
			return n
		}
	}
	if m := mulRe.FindStringSubmatch(label); m != nil {
		a, _ := strconv.Atoi(m[1])
		return func(v int) int { return v * a }
	}
	if m := divRe.FindStringSubmatch(label); m != nil {
		a, _ := strconv.Atoi(m[1])
		return func(v int) int {
			if a == 0 {
				return v
			}
			return v / a
		}
	}
	if m := replaceRe.FindStringSubmatch(label); m != nil {
		return func(v int) int {
			n, _ := strconv.Atoi(strings.ReplaceAll(strconv.Itoa(v), m[1], m[2]))
			return n
		}
	}
	switch label {
	case "oct":
		return func(v int) int {
			n, _ := strconv.Atoi(strconv.FormatInt(int64(v), 8))
			return n
		}
	case "bksp":
		return func(v int) int { return v / 10 }
	}
	return nil
}

// Button transforms the displayed value.
type Button = button

// ParseButtons extracts every button from the puzzle input.
func ParseButtons(input string) []Button {
	var buttons []Button
	for _, m := range buttonRe.FindAllStringSubmatch(input, -1) {
		if b := parseButton(m[1]); b != nil {
			buttons = append(buttons, b)
		}
	}
	return buttons
}

func P1(input string) string {
	buttons := ParseButtons(input)

	seen := map[int]bool{0: true}
	frontier := []int{0}
	for range 3 {
		var next []int
		for _, v := range frontier {
			for _, b := range buttons {
				n := b(v)
				if !seen[n] {
					seen[n] = true
					next = append(next, n)
				}
			}
		}
		frontier = next
	}

	total := 0
	for v := range seen {
		total += v
	}
	return strconv.Itoa(total)
}
