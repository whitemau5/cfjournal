//go:build ignore

// Generated at: 2026-12-11 16:01:12 +02:00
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
	l := []int{1, 3, 4, 6, 7, 9, 10, 12, 13, 15}

	ans, taken := 16, false

	for i := 0; i < n; i++ {
		var x int

		fmt.Scan(&x)

		if slices.Contains(l, x) {
			ans = min(ans, x)
			taken = true
		}
	}

	if taken {

		fmt.Println(ans)
	} else {

		fmt.Println(-1)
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
