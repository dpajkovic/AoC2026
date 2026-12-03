//	Copyright (c) Miloš Rackov 2026
//	Distributed under the Boost Software License, Version 1.0.
//	(See accompanying file LICENSE or copy at
//	https://www.boost.org/LICENSE_1_0.txt)

package p1

import (
	"strings"
	"testing"
)

const testResult = "0"

func TestP1(t *testing.T) {
	// file, err := os.Open("../testinput.txt")
	// if err != nil {
	// 	panic(err)
	// }
	// defer file.Close()

	// var testInput []string

	// scanner := bufio.NewScanner(file)
	// scanner.Split(bufio.ScanLines)
	// for scanner.Scan() {
	// 	l := scanner.Text()
	// 	testInput = append(testInput, l)
	// }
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
					`.#..#
.....
.....
.#..#
.....`, "\n"),
			},
			want: "1",
		},
		{name: "Test with sample input 3",
			args: args{
				input: strings.Split(
					`#.###
.##.#
##.##
.#.#.
.##.#`, "\n"),
			},
			want: "1",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := P1(tt.args.input); got != tt.want {
				t.Errorf("P1() = %v, want %v", got, tt.want)
			}
		})
	}
}
