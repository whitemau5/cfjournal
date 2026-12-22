//go:build ignore

/**
* Problem link: https://codeforces.com/contest/1352/problem/C
* Problem name: C. K-th Not Divisible by n
* Saved at: 2026-12-01 22:50:00 +02:00
* Notes: Used binary search to find the kth non divisible number by n,
* 		 this problem has a mathimatical solution that needs to be revised
 */

// Generated at: 2026-12-01 19:36:11 +02:00
// I'm so normal.

package main

import (
	"fmt"
	"os"
)

func testCase() {

	var n, k int64

	fmt.Scan(&n, &k)

	var l, r int64 = -1, 1e18

	for r-l > 1 {

		m := int64((r + l) / 2)

		if m-(m/n) < k {

			l = m
		} else {

			r = m
		}
	}

	fmt.Println(r)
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
