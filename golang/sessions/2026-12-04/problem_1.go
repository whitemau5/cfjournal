//go:build ignore

/**
* Problem link: https://codeforces.com/problemset/problem/451/B
* Problem name: B. Sort the Array
* Saved at: 2026-12-04 11:40:40 +02:00
* Notes: Easy problem
* Thinking time: 2 mins
* Implementation time: 14 mins
 */

// Generated at: 2026-12-04 11:23:16 +02:00
// I'm so normal.

package main

import (
	"fmt"
	"os"
)

func testCase() {

	var n int

	fmt.Scan(&n)

	a := make([]int, n)

	for i := 0; i < n; i++ {

		fmt.Scan(&a[i])
	}

	l, r := 0, 0
	for i := 1; i < n; i++ {

		if a[i] < a[i-1] {

			l = i - 1
			r = i
			for r < n && a[r] < a[r-1] {

				r++
			}

			break
		}
	}

	tl, tr := l, r-1
	for tr < n && tr > tl {

		a[tl], a[tr] = a[tr], a[tl]
		tl++
		tr--
	}

	for i := 1; i < n; i++ {

		if a[i] < a[i-1] {

			fmt.Println("no")
			return
		}
	}

	if r == 0 {
		r = 1
	}

	fmt.Println("yes")
	fmt.Println(l+1, r)
}

func main() {

	testCase()

	if os.Getenv("LOCAL") != "" {

		fmt.Println("-----------------------------")
	}
}
