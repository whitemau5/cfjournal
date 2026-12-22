//go:build ignore

/**
* Problem link: https://codeforces.com/contest/2292/problem/A
* Problem name: A. Picnic for Two
* Saved at: 2026-12-08 13:40:47 +02:00
* Notes: Easy problem
* Thinking time: 2 mins
* Implementation time: 15 mins
 */

// Generated at: 2026-12-08 13:11:01 +02:00
// I'm so normal.

package main

import (
	"fmt"
	"os"
)

func testCase() {

	var l, a, b int

	fmt.Scan(&l, &a, &b)

	x, y := make([]int, l), make([]int, l)

	for i := 0; x[i%l] != 1; i += a {
		x[i%l]++
	}

	for i := 0; y[i%l] != 1; i += b {
		y[i%l]++
	}

	ans := 0
	for i := 0; i < l; i++ {

		if x[i] == 1 && y[i] == 1 {
			ans++
		}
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
