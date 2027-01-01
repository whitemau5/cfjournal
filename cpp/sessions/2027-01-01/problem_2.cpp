/*
 * Problem link: https://codeforces.com/problemset/problem/2300/C
 * Problem name: C. Between Neighbors
 * Saved at: 2027-01-01 13:32:30 +02:00
 * Notes: Tricky binary search problem. [needs a revision]
 * Thinking time: N/A
 * Implementation time: 15 mins
 */

// Generated at: 2026-12-26 16:58:30 +02:00
// I'm so normal.

#include <bits/stdc++.h>
using namespace std;

void testCase()
{

    int n, q;

    cin >> n >> q;

    set<pair<int, int>> s;
    vector<int> a(n);

    for (int i = 0; i < n; i++)
    {

        cin >> a[i];
        s.insert({a[i], i});
    }

    while (q--)
    {

        int t;

        cin >> t;

        if (t == 1)
        {

            int p, v;
            cin >> p >> v;

            p--;
            int e = a[p];

            s.erase({e, p});
            s.insert({v, p});

            a[p] = v;
        }
        else
        {

            int x;

            cin >> x;

            int l = (*s.begin()).second;
            int r = (*s.rbegin()).second;

            if (n == 1 || !(x >= a[l] && x <= a[r]))
            {

                cout << -1 << endl;
                continue;
            }
            else
            {

                if (l > r)
                {

                    swap(l, r);
                }

                while (r - l > 1)
                {

                    int md = (l + r) / 2;

                    if (a[md] < x)
                    {

                        if (a[l] < x)
                        {
                            l = md;
                        }
                        else
                        {

                            r = md;
                        }
                    }
                    else
                    {
                        if (a[l] > x)
                        {

                            l = md;
                        }
                        else
                        {

                            r = md;
                        }
                    }
                }

                cout << l + 1 << endl;
            }
        }
    }
}

int main()
{
    ios::sync_with_stdio(false);
    cin.tie(nullptr);

    int tc;
    cin >> tc;

    while (tc--)
    {
        testCase();

        if (getenv("LOCAL") && *getenv("LOCAL"))
        {
            cout << "-----------------------------\n";
        }
    }

    return 0;
}