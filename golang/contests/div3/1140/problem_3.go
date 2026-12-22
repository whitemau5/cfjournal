//go:build ignore

// Generated at: 2026-12-11 17:16:20 +02:00
// I'm so normal.

package main

import (
	"fmt"
	"os"
)

func testCase() {

	var n, x int64

	fmt.Scan(&n, &x)

	a, ans := make([]int64, n), make([]string, n)

	for i := int64(0); i < n; i++ {

		fmt.Scan(&a[i])
	}

	for i := int64(1); i < n; i++ {

		if a[i] < a[i-1] {

			if a[i] == 1 {

				if a[i]*x >= a[i-1] {

					ans[i] = "*"
					a[i] *= x
				} else if a[i]+x >= a[i-1] {
					ans[i] = "+"
					a[i] += x

				} else {
					fmt.Println(-1)
					return
				}

			} else {

				if a[i]+x >= a[i-1] {

					ans[i] = "+"
					a[i] += x
				} else if a[i]*x >= a[i-1] {
					ans[i] = "*"
					a[i] *= x

				} else {
					fmt.Println(-1)
					return
				}
			}

		} else {
			ans[i] = "-"

		}
	}

	fmt.Print("-")

	for i := int64(1); i < n; i++ {
		fmt.Print(ans[i])
	}

	fmt.Println()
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
