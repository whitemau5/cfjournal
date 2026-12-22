//go:build ignore

/**
* Problem link: https://codeforces.com/problemset/problem/1742/C
* Problem name: C. Stripes
* Saved at: 2026-12-10 13:37:43 +02:00
* Notes: Easy problem.
* Thinking time: 1 min
* Implementation time: 10 min
 */

// Generated at: 2026-12-10 13:18:16 +02:00
// I'm so normal.

package main

import (
	"fmt"
	"os"
)

func testCase() {

	a := make([]string, 8)

	for i := 0; i < 8; i++ {

		fmt.Scan(&a[i])
	}

	for i := 0; i < 8; i++ {

		if a[i] == "RRRRRRRR" {

			fmt.Println("R")
			return
		}
	}

	fmt.Println("B")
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
