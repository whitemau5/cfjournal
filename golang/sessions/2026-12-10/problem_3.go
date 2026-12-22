//go:build ignore

/**
* Problem link: https://codeforces.com/problemset/problem/1472/C
* Problem name: C. Long Jumps
* Saved at: 2026-12-10 15:34:55 +02:00
* Notes: Easy problem
* Thinking time: 2 mins
* Implementation time: 15 mins
 */

// Generated at: 2026-12-10 15:13:07 +02:00
// I'm so normal.

package main

import (
	"fmt"
	"os"
)

func testCase() {

	var n int

	fmt.Scan(&n)

	a, dp := make([]int, n), make([]int, n)
	for i := 0; i < n; i++ {

		fmt.Scan(&a[i])
		dp[i] = a[i]
	}

	var ans int = -1e18

	for i := 0; i < n; i++ {

		if i+a[i] < n {

			dp[i+a[i]] = max(dp[i+a[i]], dp[i]+a[i+a[i]])
		}
	}

	for i := 0; i < n; i++ {

		ans = max(ans, dp[i])
	}

	fmt.Println(ans)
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
