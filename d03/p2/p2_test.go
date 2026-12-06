//	Copyright (c) Miloš Rackov 2026
//	Distributed under the Boost Software License, Version 1.0.
//	(See accompanying file LICENSE or copy at
//	https://www.boost.org/LICENSE_1_0.txt)

package p2

import (
	"strings"
	"testing"
)

// const testResult = "0"

func TestP2(t *testing.T) {
	type args struct {
		input []string
	}
	tests := []struct {
		name string
		args args
		want string
	}{
		{name: "Test with sample input 1",
			args: args{
				input: strings.Split(
					`#...#
.....
.....
.....
#...#`, "\n"),
			},
			want: "1",
		},
		{name: "Test with sample input 2",
			args: args{
				input: strings.Split(
					`.#...
....#
.....
#....
...#.`, "\n"),
			},
			want: "1",
		},
		{name: "Test with sample input 3",
			args: args{
				input: strings.Split(
					`..#..
.....
#...#
.....
..#..`, "\n"),
			},
			want: "1",
		},
		{name: "Test with sample input 4",
			args: args{
				input: strings.Split(
					`....#..
.......
#......
.......
......#
.......
..#....`, "\n"),
			},
			want: "1",
		},
		{name: "Test with sample input 5",
			args: args{
				input: strings.Split(
					`#..#..#
.......
.......
#..#..#
.......
.......
#..#..#`, "\n"),
			},
			want: "6",
		},
		{name: "Test with sample input 6",
			args: args{
				input: strings.Split(
					`..#....
....#..
.#....#
...#...
#....#.
..#....
....#..`, "\n"),
			},
			want: "6",
		},
		{name: "Test with sample input 7",
			args: args{
				input: strings.Split(
					`#.###
.##.#
##.##
.#.#.
.##.#`, "\n"),
			},
			want: "5",
		},
		{name: "Test with sample input 8",
			args: args{
				input: strings.Split(
					`#######
#######
#######
#######
#######
#######
#######`, "\n"),
			},
			want: "196",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := P2(tt.args.input); got != tt.want {
				t.Errorf("P2() = %v, want %v", got, tt.want)
			}
		})
	}
}
