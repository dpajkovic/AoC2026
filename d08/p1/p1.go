//	Copyright (c) Miloš Rackov 2026
//	Distributed under the Boost Software License, Version 1.0.
//	(See accompanying file LICENSE or copy at
//	https://www.boost.org/LICENSE_1_0.txt)

package p1

import (
	"fmt"
)

func reverseString(s string) string {
	rns := []rune(s)
	for i, j := 0, len(s)-1; i < j; i, j = i+1, j-1 {
		rns[i], rns[j] = rns[j], rns[i]
	}
	return string(rns)
}

func P1(input []string) string {
	var seed string
	var ps, pl int
	_, err := fmt.Sscanf(input[0], "Seed: %s", &seed)
	if err != nil {
		panic("Can't parse seed")
	}
	_, err = fmt.Sscanf(input[1], "Password start: %d", &ps)
	if err != nil {
		panic("Can't parse password start")
	}
	_, err = fmt.Sscanf(input[2], "Password length: %d", &pl)
	if err != nil {
		panic("Can't parse password length")
	}
	// fmt.Printf("seed: %s, ps: %d, pl: %d\n", seed, ps, pl)
	pad := seed
	step := 1
	for len(pad) <= ps+pl {
		addition := pad[step-1 : 2*step-1]
		addition = reverseString(addition)
		pad += addition
		// fmt.Printf("step: %d\naddition: %s\npad: %s", step, addition, pad)
		step++
	}
	return pad[ps-1 : ps+pl-1]
}
