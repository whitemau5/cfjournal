//go:build ignore

/**
* Problem link: https://codeforces.com/problemset/problem/339/B
* Problem name: B. Xenia and Ringroad
* Saved at: 2026-12-02 12:36:46 +02:00
* Notes: This is an easy problem, the statement was a bit misleading.
* Thinking time: 10 mins
* Implementation time: 5 mins
 */

// Generated at: 2026-12-02 12:09:04 +02:00
// I'm so normal.

package main

import (
	"fmt"
	"os"
)

func testCase() {

	var n, m int

	fmt.Scan(&n, &m)

	a := make([]int, m)

	for i := 0; i < m; i++ {
		fmt.Scan(&a[i])
	}

	var pos, time int = 1, 0

	for i := 0; i < m; i++ {

		if a[i] < pos {

			time += n - pos + a[i]
		} else {

			time += a[i] - pos
		}

		pos = a[i]
	}

	fmt.Println(time)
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
