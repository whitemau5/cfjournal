//go:build ignore

/**
* Problem link: https://codeforces.com/contest/2292/problem/D
* Problem name: D. Unexpected Precipitation
* Saved at: 2026-12-09 14:12:42 +02:00
* Notes: Hard problem, I did not get the idea that this must be a dynamic programming
*        problem since I have thought that all it needs is suffix and prefix sums and thats it.
		 [Must be revised]
* Thinking time: Did not solve it myself.
* Implementation time: 5 mins
*/

// Generated at: 2026-12-08 20:43:45 +02:00
// I'm so normal.

package main

import (
	"fmt"
	"os"
)

func testCase() {

	var n int

	fmt.Scan(&n)

	x, y := make([]int, n), make([]int, n)

	for i := 0; i < n; i++ {

		fmt.Scan(&x[i])
	}

	for i := 0; i < n; i++ {

		fmt.Scan(&y[i])
	}

	dps, dpa := 0, 0

	for i := n - 1; i >= 0; i-- {

		d := x[i] - y[i]

		ns := max(dps+d, dpa)
		na := min(dpa-d, dps)

		dpa = na
		dps = ns

	}

	if dps > 0 {

		fmt.Println("Sunny")
	} else if dps < 0 {

		fmt.Println("Aubrey")
	} else {

		fmt.Println("Draw")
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
