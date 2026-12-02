//	Copyright (c) Miloš Rackov 2025
//	Distributed under the Boost Software License, Version 1.0.
//	(See accompanying file LICENSE or copy at
//	https://www.boost.org/LICENSE_1_0.txt)

package main

import (
	"fmt"
	"os"
	"time"

	"d02/p1"
	"d02/p2"
)

func main() {
	data, err := os.ReadFile("input.txt")
	if err != nil {
		panic(err)
	}
	input := string(data)

	t := time.Now()
	p1 := p1.P1(input)
	fmt.Printf("Result for part 1: %s\nExecution time: %s\n", p1, time.Since(t))
	t = time.Now()
	p2 := p2.P2(input)
	fmt.Printf("Result for part 2: %s\nExecution time: %s\n", p2, time.Since(t))
}
