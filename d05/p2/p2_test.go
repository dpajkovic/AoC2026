//	Copyright (c) Miloš Rackov 2026
//	Distributed under the Boost Software License, Version 1.0.
//	(See accompanying file LICENSE or copy at
//	https://www.boost.org/LICENSE_1_0.txt)

package p2

import (
	"testing"
)

const testResult = "35332647"
const testInput = "[9] [*9] [/2] [1->9] [oct] [bksp]"

func TestP2(t *testing.T) {
	type args struct {
		input string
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
			if got := P2(tt.args.input); got != tt.want {
				t.Errorf("P2() = %v, want %v", got, tt.want)
			}
		})
	}
}
