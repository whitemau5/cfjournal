//go:build ignore

/**
* Problem link: https://codeforces.com/contest/2292/problem/C
* Problem name: C. Finding Shapes in the Clouds
* Saved at: 2026-12-08 20:42:27 +02:00
* Notes: Easy problem
* Thinking time: 30 mins
* Implementation time: 5 mins
 */

// Generated at: 2026-12-08 15:21:01 +02:00
// I'm so normal.

package main

import (
	"fmt"
	"os"
)

func testCase() {

	var n int
	var s string

	fmt.Scan(&n, &s)

	if len(s)%2 != 0 {

		fmt.Println("NO")
		return
	}

	for i := 1; i < n; i++ {

		if s[i] == s[i-1] {

			fmt.Println("YES")
			return
		}
	}

	fmt.Println("NO")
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
