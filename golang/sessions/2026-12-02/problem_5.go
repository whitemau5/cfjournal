//go:build ignore

/**
* Problem link: https://codeforces.com/problemset/problem/371/C
* Problem name: C. Hamburgers
* Saved at: 2026-12-02 21:23:10 +02:00
* Notes: Had a hard time solving this, what appears to be a simple idea turns out
* 		 to be so hard to implement, needs to be revised after a while.
* Thinking time: 13 mins
* Implementation time: 1 hrs
 */

// Generated at: 2026-12-02 19:07:28 +02:00
// I'm so normal.

package main

import (
	"fmt"
	"os"
)

func testCase() {

	var s string

	var nb, ns, nc, pb, ps, pc, r int
	fmt.Scan(&s, &nb, &ns, &nc, &pb, &ps, &pc, &r)

	b, c, ss := 0, 0, 0

	for _, e := range s {

		if e == 'B' {
			b++
		}

		if e == 'S' {
			ss++
		}

		if e == 'C' {
			c++
		}
	}

	cnt := 0

	need := pb*b + ps*ss + pc*c

	if b > 0 && nb > b && nb%b != 0 {

		t := (b - (nb % b)) * pb
		if r >= t {

			r -= t
			nb += b - (nb % b)
		}
	}

	if ss > 0 && ns > ss && ns%ss != 0 {

		t := (ss - (ns % ss)) * ps
		if r >= t {

			r -= t
			ns += ss - (ns % ss)
		}
	}

	if c > 0 && nc > c && nc%c != 0 {

		t := (c - (nc % c)) * pc
		if r >= t {

			r -= t
			nc += c - (nc % c)
		}
	}

	for (b > 0 && nb > 0) || (c > 0 && nc > 0) || (ss > 0 && ns > 0) {

		if b > nb {
			if (b-nb)*pb > r {

				break
			} else {

				r -= (b - nb) * pb
				nb = b
			}
		}

		if c > nc {
			if (c-nc)*pc > r {

				break
			} else {

				r -= (c - nc) * pc
				nc = c
			}
		}

		if ss > ns {
			if (ss-ns)*ps > r {

				break
			} else {

				r -= (ss - ns) * ps
				ns = ss
			}
		}

		cnt++
		nb -= b
		nc -= c
		ns -= ss
	}

	fmt.Println(cnt + r/need)
}

func main() {

	testCase()

	if os.Getenv("LOCAL") != "" {

		fmt.Println("-----------------------------")
	}
}
