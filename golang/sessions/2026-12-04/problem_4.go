//go:build ignore

/**
* Problem link: https://codeforces.com/problemset/problem/706/C
* Problem name: C. Hard problem
* Saved at: 2026-12-04 16:22:12 +02:00
* Notes: A very challenging dynamic programming problem to implement. [needs a revision]
* Thinking time: 20 mins
* Implementation time: 1.5 hrs
 */

// Generated at: 2026-12-04 14:44:19 +02:00
// I'm so normal.

package main

import (
	"fmt"
	"os"
)

func reverse(s string) string {
	r := []rune(s)
	for i, j := 0, len(r)-1; i < j; i, j = i+1, j-1 {
		r[i], r[j] = r[j], r[i]
	}
	return string(r)
}

func testCase() {

	var n int

	fmt.Scan(&n)

	type pair struct {
		o, r string
	}

	a := make([]pair, n+1)
	c := make([]int64, n+1)

	for i := 1; i <= n; i++ {

		fmt.Scan(&c[i])
	}

	for i := 1; i <= n; i++ {
		var s string

		fmt.Scan(&s)
		a[i] = pair{s, reverse(s)}
	}

	dp := make([][2]int64, n+1)

	for i := 1; i <= n; i++ {

		dp[i][0], dp[i][1] = 1e18, 1e18

		if a[i].o >= a[i-1].o {
			dp[i][0] = dp[i-1][0]
		}

		if a[i].o >= a[i-1].r {
			dp[i][0] = min(dp[i][0], dp[i-1][1])
		}

		if a[i].r >= a[i-1].o {
			dp[i][1] = dp[i-1][0] + c[i]
		}

		if a[i].r >= a[i-1].r {
			dp[i][1] = min(dp[i][1], dp[i-1][1]+c[i])
		}

		if dp[i][0] == 1e18 && dp[i][1] == 1e18 {

			fmt.Println(-1)
			return
		}
	}

	fmt.Println(min(dp[n][0], dp[n][1]))
}

func main() {

	testCase()

	if os.Getenv("LOCAL") != "" {

		fmt.Println("-----------------------------")
	}
}
