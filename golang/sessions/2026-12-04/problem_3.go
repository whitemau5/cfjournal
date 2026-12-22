//go:build ignore

/**
* Problem link: https://codeforces.com/problemset/problem/455/A
* Problem name: A. Boredom
* Saved at: 2026-12-04 13:52:53 +02:00
* Notes: I didn't get the idea of dynamic programming at the first glance yet
*        after 2 wrong submissions I go the idea. [needs a revision]
* Thinking time: 15 mins
* Implementation time: 16 mins
 */

// Generated at: 2026-12-04 12:40:54 +02:00
// I'm so normal.

package main

import (
	"fmt"
	"os"
	"slices"
)

func testCase() {

	var n int

	fmt.Scan(&n)

	a := make([]int, 0, n)
	m := make(map[int]int)

	for i := 0; i < n; i++ {

		var x int
		fmt.Scan(&x)

		if m[x] == 0 {
			a = append(a, x)
		}
		m[x]++
	}

	slices.Sort(a)

	dp := make([]int, len(a)+2)

	for i, e := range a {

		idx := i + 2

		dp[idx] = e * m[e]

		if i > 0 {

			if e-a[i-1] > 1 {
				dp[idx] += dp[idx-1]
			} else {
				dp[idx] = max(dp[idx]+dp[idx-2], dp[idx-1])
			}
		}

	}

	fmt.Println(dp[len(dp)-1])
}

func main() {

	testCase()

	if os.Getenv("LOCAL") != "" {

		fmt.Println("-----------------------------")
	}
}
