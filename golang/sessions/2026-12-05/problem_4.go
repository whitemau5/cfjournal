//go:build ignore

/**
* Problem link: https://codeforces.com/contest/2278/problem/D
* Problem name: D. Lock and Unlock
* Saved at: 2026-12-05 20:33:29 +02:00
* Notes: I got the solution idea, yet could not implement this problem by hand alone. [needs a revision]
* Thinking time: 10 mins
* Implementation time: 1 hrs
 */

// Generated at: 2026-12-05 16:40:41 +02:00
// I'm so normal.

package main

import (
	"fmt"
	"os"
	"slices"
	"sort"
)

func cost(m, n int, a, p []int) int {

	idx := sort.Search(len(a), func(i int) bool {
		return a[i] > m
	})

	return idx*m - p[idx-1] + (p[n-1] - p[idx-1]) - (n-idx)*m
}

func testCase() {

	var n int

	fmt.Scan(&n)

	a, p := make([]int, n), make([]int, n)
	for i := 0; i < n; i++ {

		fmt.Scan(&a[i])
	}

	slices.Sort(a)

	p[0] = a[0]

	for i := 1; i < n; i++ {
		p[i] += p[i-1] + a[i]

	}

	var l, r = a[0] - 1, a[n-1] + 1

	for r-l > 1 {

		m := (r + l) / 2

		if cost(m, n, a, p) <= cost(m+1, n, a, p) {

			r = m
		} else {

			l = m
		}
	}

	fmt.Println(cost(r, n, a, p), a[n-1]-a[0])
}

func main() {
	var tc int

	fmt.Scanln(&tc)

	for tc > 0 {
		testCase()
		tc--

		if os.Getenv("LOCAL") != "" {

			fmt.Println("-----------------------------")
		}
	}
}
