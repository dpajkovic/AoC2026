//	Copyright (c) Miloš Rackov 2026
//	Distributed under the Boost Software License, Version 1.0.
//	(See accompanying file LICENSE or copy at
//	https://www.boost.org/LICENSE_1_0.txt)

package p1

import (
	"testing"
)

// const testResult = "0"

func TestP1(t *testing.T) {
	type args struct {
		input string
	}
	tests := []struct {
		name string
		args args
		want string
	}{
		{name: "Test robot 1",
			args: args{
				input: "obbvb",
			},
			want: "16",
		},
		{name: "Test robot 2",
			args: args{
				input: "roygbv",
			},
			want: "11",
		},
		{name: "Test robot 3",
			args: args{
				input: "vbgyor",
			},
			want: "30",
		},
		{name: "Test robot 4",
			args: args{
				input: "vvvvvv",
			},
			want: "35",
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
