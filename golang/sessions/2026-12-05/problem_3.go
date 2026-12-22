//go:build ignore

/**
* Problem link: https://codeforces.com/contest/2278/problem/C
* Problem name: C. Math and Physics
* Saved at: 2026-12-05 16:28:16 +02:00
* Notes: Tricky easy problem, but I found it pretty hard to solve this one
*        I didn't think of the edge cases properly which costed me time to solve this.
* Thinking time: 20 mins
* Implementation time: 1 hrs
 */

// Generated at: 2026-12-05 15:15:38 +02:00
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

	ans, cnt := 0, 0

	a := make([]int, n)

	for i := 0; i < n; i++ {

		fmt.Scan(&a[i])

		if a[i] == 1 {

			cnt++
		}

		ans += a[i]
	}

	if cnt == n {

		fmt.Println(-1)
	} else {

		if cnt == n-1 && (a[0] != 1 || a[n-1] != 1) {

			fmt.Println(slices.Max(a))
		} else if cnt == n-2 && a[0] != 1 && a[n-1] != 1 {

			fmt.Println(a[0] + a[n-1] - 1)
		} else {

			fmt.Println(ans - 1)

		}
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
