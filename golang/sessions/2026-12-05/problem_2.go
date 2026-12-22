//go:build ignore

/**
* Problem link: https://codeforces.com/contest/2278/problem/B
* Problem name: B. Stakes and Shapes
* Saved at: 2026-12-05 15:13:34 +02:00
* Notes: Easy problem
* Thinking time: 5 mins
* Implementation time: 5 mins
 */

// Generated at: 2026-12-05 15:07:54 +02:00
// I'm so normal.

package main

import (
	"fmt"
	"os"
)

func testCase() {

	var r, s, p int

	fmt.Scan(&r, &s, &p)

	n := r + s + p

	if r >= max(s, p) {

		for i := 0; i < n; i++ {
			fmt.Print("P")
		}
		fmt.Println()
		return
	}

	if p >= max(s, r) {

		for i := 0; i < n; i++ {
			fmt.Print("S")
		}
		fmt.Println()
		return
	}

	if s >= max(r, p) {

		for i := 0; i < n; i++ {
			fmt.Print("R")
		}
		fmt.Println()
		return
	}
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
