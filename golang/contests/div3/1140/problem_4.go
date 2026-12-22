//go:build ignore

// Generated at: 2026-12-11 17:41:59 +02:00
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

	pl, pr, pu, pd, ans := 0, 0, 0, 0, 0

	for i := 0; i < n; i++ {

		if s[i] == 'L' {
			pl++
			pu = 0
			pd = 0
		}

		if s[i] == 'R' {
			pr++
			pu = 0
			pd = 0
		}

		if s[i] == 'U' {
			pu++
			pl = 0
			pr = 0
		}

		if s[i] == 'D' {
			pd++
			pl = 0
			pr = 0
		}

		if i > 0 {
			if (s[i] == 'L' && s[i-1] == 'R') || (s[i] == 'R' && s[i-1] == 'L') {
				ans += pl + pr - 1
			}

			if (s[i] == 'U' && s[i-1] == 'D') || (s[i] == 'D' && s[i-1] == 'U') {
				ans += pu + pd - 1
			}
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
