//	Copyright (c) Miloš Rackov 2026
//	Distributed under the Boost Software License, Version 1.0.
//	(See accompanying file LICENSE or copy at
//	https://www.boost.org/LICENSE_1_0.txt)

package p2

import (
	"fmt"
	"math"
)

const startOffset = 100000000000000

// tri returns the number of characters in chunks 1..k (chunk k has k characters).
func tri(k int) int {
	return k * (k + 1) / 2
}

// locate returns the chunk number k (1-based) and the offset j inside that
// chunk for the character at distance d past the end of the seed, i.e. the
// k with tri(k-1) <= d < tri(k).
func locate(d int) (k, j int) {
	k = int((math.Sqrt(float64(8*d+1))-1)/2) + 1
	// Correct any floating point error.
	for tri(k-1) > d {
		k--
	}
	for tri(k) <= d {
		k++
	}
	return k, d - tri(k-1)
}

func P2(input []string) string {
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

	n := len(seed)
	lo := ps + startOffset - 1 // 0-based index of the first password letter
	hi := lo + pl              // exclusive

	// Chunk k is the reverse of pad[k-1 : 2k-1], so reaching the chunk that
	// holds the last needed letter only requires a prefix of about 2*kMax
	// characters, which is tiny compared to the full string.
	kMax, _ := locate(hi - 1 - n)
	need := 2 * kMax

	pad := []byte(seed)
	for k := 1; len(pad) < need; k++ {
		for i := 2*k - 2; i >= k-1; i-- { // reverse of pad[k-1 : 2k-1]
			pad = append(pad, pad[i])
		}
	}

	out := make([]byte, 0, pl)
	for i := lo; i < hi; i++ {
		if i < len(pad) {
			out = append(out, pad[i])
			continue
		}
		k, j := locate(i - n)
		out = append(out, pad[2*k-2-j]) // j-th letter of the reversed slice
	}
	return string(out)
}
