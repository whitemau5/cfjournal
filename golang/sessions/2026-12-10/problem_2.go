//go:build ignore

/**
* Problem link: https://codeforces.com/problemset/problem/1791/D
* Problem name: D. Distinct Split
* Saved at: 2026-12-10 14:26:34 +02:00
* Notes: Easy problem
* Thinking time: 1 min
* Implementation time: 15 mins
 */

// Generated at: 2026-12-10 13:40:49 +02:00
// I'm so normal.

package main

import (
	"fmt"
	"os"
)

func testCase() {

	var n int
	var s string

	fmt.Scan(&n, &s)

	pf, sf := make([]int, n), make([]int, n)
	pms, smp := make(map[rune]struct{}), make(map[rune]struct{})

	for i := 0; i < n; i++ {
		if i == 0 {
			pf[i] = 1
			pms[rune(s[0])] = struct{}{}
		} else {
			r := rune(s[i])
			if _, ok := pms[r]; !ok {

				pf[i] = 1
				pms[r] = struct{}{}
			}

			pf[i] += pf[i-1]
		}
	}

	for i := n - 1; i >= 0; i-- {
		if i == n-1 {
			sf[n-1] = 1
			smp[rune(s[n-1])] = struct{}{}
		} else {
			r := rune(s[i])
			if _, ok := smp[r]; !ok {

				sf[i] = 1
				smp[r] = struct{}{}
			}

			sf[i] += sf[i+1]
		}
	}

	var ans int = -1e18

	for i := 0; i < n-1; i++ {

		ans = max(ans, pf[i]+sf[i+1])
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
