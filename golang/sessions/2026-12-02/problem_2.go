//go:build ignore

/**
* Problem link: https://codeforces.com/problemset/problem/279/B
* Problem name: B. Books
* Saved at: 2026-12-02 14:20:28 +02:00
* Notes: I did not take that much to figure out the two pointers soluton yet I have struggled to implement this one.
* Thinking time: 8 mins
* Implementation time: 30 mins
 */

// Generated at: 2026-12-02 12:56:11 +02:00
// I'm so normal.

package main

import (
	"fmt"
	"os"
)

func testCase() {

	var n, t int

	mx := 0
	fmt.Scan(&n, &t)

	a := make([]int, n)
	for i := 0; i < n; i++ {

		fmt.Scan(&a[i])
	}

	if n == 1 {
		if a[0] <= t {

			fmt.Println(1)
		} else {

			fmt.Println(0)
		}
		return
	}

	l, r, s := 0, 0, 0

	for r < n {

		for r < n && a[r] <= t {

			t -= a[r]
			r++
			s++
		}

		mx = max(mx, s)

		if l < n {

			t += a[l]
		}
		l++
		s--

	}

	fmt.Println(mx)
}

func main() {
	// var tc int

	// fmt.Scanln(&tc)

	// for tc > 0 {
	testCase()
	// tc--

	if os.Getenv("LOCAL") != "" {

		fmt.Println("-----------------------------")
	}
	// }
}
