//go:build ignore

/**
* Problem link: https://codeforces.com/problemset/problem/431/B
* Problem name: B. Shower Line
* Saved at: 2026-12-02 19:00:43 +02:00
* Notes: I had a hard time getting the idea of the solution, I went to bruteforce it
* 		 because the problem allows me to do so, and I found a hard time implementing it,
* 		 moral of the story: this problem needs a revision after some time. (I liked it tho).
* Thinking time: 30 mins
* Implementation time: 30 mins
 */

// Generated at: 2026-12-02 17:28:57 +02:00
// I'm so normal.

package main

import (
	"fmt"
	"os"
)

func permutations(n int) [][]int {
	if n < 0 {
		return nil
	}

	nums := make([]int, n)
	for i := range nums {
		nums[i] = i + 1
	}

	var result [][]int

	var backtrack func(start int)
	backtrack = func(start int) {
		if start == n {
			perm := make([]int, n)
			copy(perm, nums)
			result = append(result, perm)
			return
		}

		for i := start; i < n; i++ {
			nums[start], nums[i] = nums[i], nums[start]
			backtrack(start + 1)
			nums[start], nums[i] = nums[i], nums[start]
		}
	}

	backtrack(0)
	return result
}

func testCase() {

	var grid [5][5]int

	for i := 0; i < 5; i++ {
		for j := 0; j < 5; j++ {

			fmt.Scan(&grid[i][j])
		}
	}

	a := permutations(5)

	ans := 0

	for i := 0; i < 120; i++ {

		cur := grid[a[i][0]-1][a[i][1]-1] +
			grid[a[i][2]-1][a[i][3]-1] +
			grid[a[i][1]-1][a[i][2]-1] +
			grid[a[i][3]-1][a[i][4]-1] +
			grid[a[i][2]-1][a[i][3]-1] +
			grid[a[i][3]-1][a[i][4]-1] +

			grid[a[i][1]-1][a[i][0]-1] +
			grid[a[i][3]-1][a[i][2]-1] +
			grid[a[i][2]-1][a[i][1]-1] +
			grid[a[i][4]-1][a[i][3]-1] +
			grid[a[i][3]-1][a[i][2]-1] +
			grid[a[i][4]-1][a[i][3]-1]

		if cur > ans {

			ans = cur
		}
	}

	fmt.Println(ans)
}

func main() {

	testCase()

	if os.Getenv("LOCAL") != "" {

		fmt.Println("-----------------------------")
	}
}
