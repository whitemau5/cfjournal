//go:build ignore

// Generated at: 2026-12-11 17:05:36 +02:00
// I'm so normal.

package main

import (
	"cmp"
	"fmt"
	"os"
	"slices"
)

func testCase() {

	var n int64

	fmt.Scan(&n)

	type pair struct {
		v, i int64
	}

	a := make([]pair, n)

	for i := int64(0); i < n; i++ {

		var x int64

		fmt.Scan(&x)
		a[i] = pair{x, i}
	}

	slices.SortStableFunc(a, func(a, b pair) int {
		return cmp.Compare(b.v, a.v)
	})

	var ans int64 = a[0].i

	for i := int64(0); i < n-1; i++ {

		diff := a[i].i - a[i+1].i
		if diff < 0 {
			diff = -diff
		}
		ans += diff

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
