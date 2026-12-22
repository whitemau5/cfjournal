//go:build ignore

/**
* Problem link: https://codeforces.com/contest/2292/problem/B
* Problem name: B. Grapefruit Juice
* Saved at: 2026-12-08 14:39:41 +02:00
* Notes: Easy problem
* Thinking time: 2 mins
* Implementation time: 15 mins
 */

// Generated at: 2026-12-08 13:44:51 +02:00
// I'm so normal.

package main

import (
	"fmt"
	"os"
	"slices"
)

func testCase() {

	var n, k, p int

	fmt.Scan(&n, &k, &p)

	a := make([]int, n)

	for i := 0; i < n; i++ {

		fmt.Scan(&a[i])
	}

	slices.Sort(a)

	idx, ans := 0, 0

	for idx < n {

		cur := 0
		if idx+k > n {

			break
		}

		sz := idx + k
		for j := idx; j < sz; j++ {

			cur += a[j]
		}

		if cur <= p {

			ans += p
			idx += k
		} else {

			break
		}
	}

	for i := idx; i < n; i++ {

		ans += a[i]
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
