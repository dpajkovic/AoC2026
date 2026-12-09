//	Copyright (c) Miloš Rackov 2026
//	Distributed under the Boost Software License, Version 1.0.
//	(See accompanying file LICENSE or copy at
//	https://www.boost.org/LICENSE_1_0.txt)

package p1

import (
	"strings"
	"testing"
)

func TestP1(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "Test with first sample", input: `...#..
......
F...F.
L..7..
......
...#..`, want: "290521"},
		{name: "Test with tiny mainboard", input: `F-7
|#|
L-J`, want: "50104"},
		{name: "Test with larger sample", input: `..........
.|.F..|...
..|....-..
...L.F-..J
L...#...-.
.....-...|
..7#L..|..
|.........
..||..-.-.
..........`, want: "1853455"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := P1(strings.Split(tt.input, "\n")); got != tt.want {
				t.Errorf("P1() = %v, want %v", got, tt.want)
			}
		})
	}
}
