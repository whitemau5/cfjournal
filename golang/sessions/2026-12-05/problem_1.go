//go:build ignore

/**
* Problem link: https://codeforces.com/contest/2278/problem/A
* Problem name: A. Fraction and Six
* Saved at: 2026-12-05 14:53:21 +02:00
* Notes: Easy problem.
* Thinking time: 3 mins
* Implementation time: 19 mins
 */

// Generated at: 2026-12-05 14:33:28 +02:00
// I'm so normal.

package main

import (
	"fmt"
	"os"
	"slices"
)

func testCase() {

	var n, m int
	var x, y string

	fmt.Scan(&n, &m, &x, &y)

	q, p := []rune(y), []rune(x)

	for i := 0; i < m; i++ {

		ok := false
		for j := 0; j < n; j++ {

			if p[j] == q[i] {
				p[j] = '-'
				ok = true
				break
			}
		}

		if !ok {
			fmt.Println("NO")
			return
		}
	}

	var res []rune
	for i := 0; i < n; i++ {

		if p[i] != '-' {

			res = append(res, p[i])
		}
	}

	slices.Sort(res)
	if string(res) == "isx" {
		fmt.Println("YES")
	} else {
		fmt.Println("NO")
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
