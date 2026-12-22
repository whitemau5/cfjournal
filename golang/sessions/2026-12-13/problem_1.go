//go:build ignore

/**
* Problem link: https://codeforces.com/contest/2295/problem/E
* Problem name: E. Division Path
* Saved at: 2026-12-13 13:21:38 +02:00
* Notes: Easy DP problem with 2d array to solve it, I needed to write this exact code in c++ to get it accepted.
* Thinking time:10 mins
* Implementation time: 5 mins
 */

// Generated at: 2026-12-13 12:52:58 +02:00
// I'm so normal.

package main

import (
	"fmt"
	"os"
)

func testCase() {

	var n int

	fmt.Scan(&n)

	const sz = 1001
	var dp [sz][sz]int

	mxx, mxy := 0, 0

	for i := 0; i < n; i++ {
		var x, y int

		fmt.Scan(&x, &y)
		dp[x][y]++
		mxx = max(x, mxx)
		mxy = max(y, mxy)
	}

	for i := 1; i <= mxx; i++ {
		for j := 1; j <= mxy; j++ {

			dp[i][j] = max(dp[i-1][j], dp[i][j-1]) + dp[i][j]
		}
	}

	fmt.Println(dp[mxx][mxy])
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
