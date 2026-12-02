//	Copyright (c) Miloš Rackov 2025
//	Distributed under the Boost Software License, Version 1.0.
//	(See accompanying file LICENSE or copy at
//	https://www.boost.org/LICENSE_1_0.txt)

package p1

import (
	"sort"
	"strconv"
)

func P1(input []string) string {

	m := make(map[int]int)

	for _, l := range input {
		i, _ := strconv.Atoi(l)
		m[i] = m[i] + 1
	}

	var sortId []int

	for k := range m {
		sortId = append(sortId, k)
	}

	sort.SliceStable(sortId, func(i, j int) bool {
		return m[sortId[i]] > m[sortId[j]]
	})

	res := sortId[0] * sortId[1] * sortId[2]

	return strconv.Itoa(res)
}
