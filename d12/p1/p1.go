//	Copyright (c) Miloš Rackov 2026
//	Distributed under the Boost Software License, Version 1.0.
//	(See accompanying file LICENSE or copy at
//	https://www.boost.org/LICENSE_1_0.txt)

package p1

import (
	"container/heap"
	"image"
	"strconv"
	"strings"
)

const (
	expansions = 8
	entryRoom  = 'T'
	inf        = int64(-1)
)

// Sides in the order N, E, S, W; dirs[i] is the step through side i.
var dirs = [4]image.Point{{X: 0, Y: -1}, {X: 1, Y: 0}, {X: 0, Y: 1}, {X: -1, Y: 0}}

// matrix holds the shortest distances between the four center doors of a room.
type matrix [4][4]int64

type room struct {
	rec []string
	mun []string
}

func parse(input []string) map[byte]room {
	rooms := map[byte]room{}
	for i := 0; i < len(input); i++ {
		if !strings.HasPrefix(input[i], "Room \"") {
			continue
		}
		name := input[i][6]
		n := len(input[i+2])
		rooms[name] = room{rec: input[i+2 : i+2+n], mun: input[i+3+n : i+3+2*n]}
		i += 2 + 2*n
	}
	return rooms
}

// doorCells returns the four center door cells (N, E, S, W) of an n×n room.
func doorCells(n int) [4]image.Point {
	c := n / 2
	return [4]image.Point{{X: c, Y: 0}, {X: n - 1, Y: c}, {X: c, Y: n - 1}, {X: 0, Y: c}}
}

// mundaneMatrix runs a BFS over the walls/floor diagram of a room.
func mundaneMatrix(r room) matrix {
	n := len(r.mun)
	bounds := image.Rect(0, 0, n, n)
	doors := doorCells(n)
	var m matrix
	for a, start := range doors {
		dist := map[image.Point]int64{start: 0}
		queue := []image.Point{start}
		for len(queue) > 0 {
			cur := queue[0]
			queue = queue[1:]
			for _, d := range dirs {
				p := cur.Add(d)
				if !p.In(bounds) || r.mun[p.Y][p.X] != '.' {
					continue
				}
				if _, seen := dist[p]; !seen {
					dist[p] = dist[cur] + 1
					queue = append(queue, p)
				}
			}
		}
		for b, door := range doors {
			if v, ok := dist[door]; ok {
				m[a][b] = v
			} else {
				m[a][b] = inf
			}
		}
	}
	return m
}

type node struct {
	pos  image.Point
	side int
}

type item struct {
	n node
	d int64
}

type queue []item

func (q queue) Len() int           { return len(q) }
func (q queue) Less(i, j int) bool { return q[i].d < q[j].d }
func (q queue) Swap(i, j int)      { q[i], q[j] = q[j], q[i] }
func (q *queue) Push(x any)        { *q = append(*q, x.(item)) }
func (q *queue) Pop() any {
	o := *q
	x := o[len(o)-1]
	*q = o[:len(o)-1]
	return x
}

// expand builds the matrix of a room whose children (given by names in rec)
// have the matrices in prev. Every room is reduced to its four center doors,
// which line up with the center doors of the neighbouring rooms.
func expand(r room, prev map[byte]matrix) matrix {
	n := len(r.rec)
	bounds := image.Rect(0, 0, n, n)
	c := n / 2
	ports := [4]node{
		{image.Pt(c, 0), 0}, {image.Pt(n-1, c), 1}, {image.Pt(c, n-1), 2}, {image.Pt(0, c), 3},
	}
	var m matrix
	for a, start := range ports {
		dist := map[node]int64{}
		q := &queue{{start, 0}}
		for q.Len() > 0 {
			it := heap.Pop(q).(item)
			if _, done := dist[it.n]; done {
				continue
			}
			dist[it.n] = it.d
			child := prev[r.rec[it.n.pos.Y][it.n.pos.X]]
			for b := 0; b < 4; b++ {
				if w := child[it.n.side][b]; w != inf {
					if _, done := dist[node{it.n.pos, b}]; !done {
						heap.Push(q, item{node{it.n.pos, b}, it.d + w})
					}
				}
			}
			// Hop through the door into the neighbouring room.
			s := it.n.side
			np := it.n.pos.Add(dirs[s])
			if np.In(bounds) {
				nn := node{np, (s + 2) % 4}
				if _, done := dist[nn]; !done {
					heap.Push(q, item{nn, it.d + 1})
				}
			}
		}
		for b, port := range ports {
			if v, ok := dist[port]; ok {
				m[a][b] = v
			} else {
				m[a][b] = inf
			}
		}
	}
	return m
}

// solve returns the distance from the center door on the west side of the
// entry room to the one on its east side after the given number of expansions.
func solve(input []string, expansions int) int64 {
	rooms := parse(input)
	cur := map[byte]matrix{}
	for name, r := range rooms {
		cur[name] = mundaneMatrix(r)
	}
	for i := 0; i <= expansions; i++ {
		next := map[byte]matrix{}
		for name, r := range rooms {
			next[name] = expand(r, cur)
		}
		cur = next
	}
	return cur[entryRoom][3][1]
}

func P1(input []string) string {
	return strconv.FormatInt(solve(input, expansions), 10)
}
