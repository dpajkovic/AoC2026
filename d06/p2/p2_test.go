//	Copyright (c) Miloš Rackov 2026
//	Distributed under the Boost Software License, Version 1.0.
//	(See accompanying file LICENSE or copy at
//	https://www.boost.org/LICENSE_1_0.txt)

package p2

import (
	"bufio"
	"image"
	"os"
	"testing"
)

const testResult = "12,22"

func TestP2(t *testing.T) {
	file, err := os.Open("../testinput.txt")
	if err != nil {
		panic(err)
	}
	defer file.Close()

	var testInput []string

	scanner := bufio.NewScanner(file)
	scanner.Split(bufio.ScanLines)
	for scanner.Scan() {
		l := scanner.Text()
		testInput = append(testInput, l)
	}
	type args struct {
		input []string
	}
	tests := []struct {
		name string
		args args
		want string
	}{
		{name: "Test with sample input",
			args: args{
				input: testInput,
			},
			want: testResult,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// The sample uses smaller anchors than the real puzzle and asks for light 7.
			sampleAnchors := [3]image.Point{image.Pt(11, 20), image.Pt(10, 22), image.Pt(12, 20)}
			if got := solve(tt.args.input, sampleAnchors, 7); got != tt.want {
				t.Errorf("solve() = %v, want %v", got, tt.want)
			}
		})
	}
}
