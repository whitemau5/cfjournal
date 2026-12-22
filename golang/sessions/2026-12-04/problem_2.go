//go:build ignore

/**
* Problem link: https://codeforces.com/problemset/problem/580/B
* Problem name: B. Kefa and Company
* Saved at: 2026-12-04 12:34:07 +02:00
* Notes: Easy problem
* Thinking time: 15 mins
* Implementation time: 8 mins
 */

// Generated at: 2026-12-04 11:42:47 +02:00
// I'm so normal.

package main

import (
	"cmp"
	"fmt"
	"os"
	"slices"
)

func abs(a, b int) int {
	if a > b {
		return a - b
	}
	return b - a
}

func testCase() {

	var n, d int

	fmt.Scan(&n, &d)

	type pair struct {
		m, f int
	}

	p := make([]pair, n)

	for i := 0; i < n; i++ {

		var m, f int

		fmt.Scan(&m, &f)
		p[i] = pair{m, f}
	}

	slices.SortStableFunc(p, func(a, b pair) int {
		// reversing the parameters will reverse the order.
		return cmp.Compare(a.m, b.m)
	})

	l, r, mx := 0, 0, 0
	c := 0

	for l < n && r < n {

		for r < n && abs(p[r].m, p[l].m) < d {

			c += p[r].f
			r++
		}

		mx = max(mx, c)

		c = max(0, c-p[l].f)
		l++
	}

	fmt.Println(mx)
}

func main() {

	testCase()

	if os.Getenv("LOCAL") != "" {

		fmt.Println("-----------------------------")
	}
}
