//go:build ignore

/**
* Problem link: https://codeforces.com/problemset/problem/474/B
* Problem name: B. Worms
* Saved at: 2026-12-02 17:26:01 +02:00
* Notes: Easy binary search problem.
* Thinking time: 5 mins
* Implementation time: 10 mins
 */

// Generated at: 2026-12-02 17:07:06 +02:00
// I'm so normal.

package main

import (
	"fmt"
	"os"
)

func testCase() {

	var n, q int

	fmt.Scan(&n)

	a := make([]int, n)

	for i := 0; i < n; i++ {

		var x int

		fmt.Scan(&x)

		if i > 0 {
			x += a[i-1]
		}

		a[i] = x
	}

	fmt.Scan(&q)

	for q > 0 {

		var e int

		fmt.Scan(&e)

		var l, r int = -1, n

		for r-l > 1 {

			m := (l + r) / 2

			if a[m] < e {
				l = m
			} else {

				r = m
			}
		}

		q--
		fmt.Println(r + 1)
	}
}

func main() {

	testCase()

	if os.Getenv("LOCAL") != "" {

		fmt.Println("-----------------------------")
	}
}
