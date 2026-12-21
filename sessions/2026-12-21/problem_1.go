//go:build ignore

/**
* Problem link: https://codeforces.com/problemset/problem/339/D
* Problem name: D. Xenia and Bit Operations
* Saved at: 2026-12-21 22:28:42 +02:00
* Notes: Used segement tree to solve this problem
* Thinking time: 10 mins
* Implementation time: 20 mins
 */

// Generated at: 2026-12-21 21:31:41 +02:00
// I'm so normal.

package main

import (
	"fmt"
	"os"
)

var seg []int64

func build(id, l, r, d, c int) int64 {

	if l == r {

		return seg[id]
	}

	md := (l + r) / 2

	if (d-c)%2 == 1 {

		seg[id] = build(2*id, l, int(md), d, c+1) ^ build(2*id+1, int(md)+1, r, d, c+1)
		return seg[id]
	} else {

		seg[id] = build(2*id, l, int(md), d, c+1) | build(2*id+1, int(md)+1, r, d, c+1)
		return seg[id]
	}
}

func update(id, l, r, ql, qr, d, c int, v int64) int64 {

	if l > qr || r < ql {

		return seg[id]
	}

	if ql <= l && qr >= r {
		seg[id] = v
		return seg[id]
	}

	md := (l + r) / 2

	if (d-c)%2 == 1 {

		seg[id] = update(2*id, l, int(md), ql, qr, d, c+1, v) ^ update(2*id+1, int(md)+1, r, ql, qr, d, c+1, v)
		return seg[id]
	} else {

		seg[id] = update(2*id, l, int(md), ql, qr, d, c+1, v) | update(2*id+1, int(md)+1, r, ql, qr, d, c+1, v)
		return seg[id]
	}
}

func testCase() {

	var n, m int

	fmt.Scan(&n, &m)

	sz, d := 1, 0

	for sz <= n {

		sz *= 2
		d++
	}

	a := make([]int64, sz)

	for i := 0; i < sz; i++ {

		fmt.Scan(&a[i])
	}

	seg = make([]int64, 2*sz)

	for i := 0; i < sz; i++ {
		seg[sz+i] = a[i]
	}

	build(1, 0, sz-1, int(d), 1)

	for i := 0; i < m; i++ {

		var x int
		var y int64

		fmt.Scan(&x, &y)

		x--
		update(1, 0, sz-1, x, x, d, 1, y)

		fmt.Println(seg[1])
	}

}

func main() {

	testCase()

	if os.Getenv("LOCAL") != "" {

		fmt.Println("-----------------------------")
	}
}
