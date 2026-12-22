//go:build ignore

/**
* Problem link: https://codeforces.com/contest/2293/problem/C
* Problem name: C. Suitable Pairs
* Saved at: 2026-12-16 15:49:32 +02:00
* Notes: Did not come with the solution idea myself, yet I understood it.
* Thinking time: 30 mins
* Implementation time: 50 mins
 */

// Generated at: 2026-12-16 13:15:24 +02:00
// I'm so normal.

package main

import (
	"fmt"
	"os"
)

func testCase() {

	var n int

	fmt.Scan(&n)

	type pair struct {
		m, l int
	}

	a, mp := make([]int, n), make(map[int]pair)

	for i := 0; i < n; i++ {

		fmt.Scan(&a[i])
	}

	var ans, l int = 0, 0

	for i := 0; i < n; i++ {

		if v, ok := mp[a[i]]; !ok {

			mp[a[i]] = pair{m: i, l: -1}
		} else {

			if l <= v.m {

				if v.l != -1 && l <= v.l {

					ans += 2
				} else {

					ans++
				}

			}

			l = max(l, mp[a[i]].m)
			mp[a[i]] = pair{m: i, l: mp[a[i]].m}
		}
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
