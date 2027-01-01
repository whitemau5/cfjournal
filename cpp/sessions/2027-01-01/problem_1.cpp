/*
 * Problem link: https://codeforces.com/problemset/problem/1479/A
 * Problem name: A. Searching Local Minimum
 * Saved at: 2027-01-01 13:30:09 +02:00
 * Notes: Tricky binary search problem. [needs a revision]
 * Thinking time: N/A
 * Implementation time: 15 mins
 */

// Generated at: 2027-01-01 12:40:02 +02:00
// I'm so normal.

#include <bits/stdc++.h>
using namespace std;

const int MAXN = 100010;
int a[MAXN];

void query(int idx, int n)
{

    if (a[idx] != 0)
    {

        return;
    }

    if (idx >= 1 && idx <= n)
    {

        cout << "? " << idx << endl;
        cin >> a[idx];
    }
}

void testCase()
{

    int n;

    cin >> n;

    int l = 1, r = n;
    a[0] = a[n + 1] = n + 1;

    while (r > l)
    {

        int md = (l + r) / 2;

        query(md, n);
        query(md + 1, n);

        if (a[md] < a[md + 1])
        {

            r = md;
        }
        else
        {

            l = md + 1;
        }
    }

    cout << "! " << l << endl;
}

int main()
{
    ios::sync_with_stdio(false);
    cin.tie(nullptr);

    testCase();

    if (getenv("LOCAL") && *getenv("LOCAL"))
    {
        cout << "-----------------------------\n";
    }

    return 0;
}
