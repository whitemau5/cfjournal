/*
 * Problem link: https://codeforces.com/problemset/problem/1195/C
 * Problem name: C. Basketball Exercise
 * Saved at: 2026-12-24 18:41:00 +02:00
 * Notes: Simple 2D dynamic programming problem
 * Thinking time: 15 mins
 * Implementation time: 5 mins
 */

// Generated at: 2026-12-24 00:28:13 +02:00
// I'm so normal.

#include <bits/stdc++.h>
using namespace std;

void testCase()
{

    int n;

    cin >> n;

    vector<long long> a(n + 1), b(n + 1);
    vector<vector<long long>> dp(n + 1, vector<long long>(2));

    for (int i = 1; i <= n; i++)
    {

        cin >> a[i];
    }

    for (int i = 1; i <= n; i++)
    {

        cin >> b[i];
    }

    for (int i = 1; i <= n; i++)
    {

        dp[i][0] = max(dp[i - 1][1] + a[i], dp[i - 1][0]);
        dp[i][1] = max(dp[i - 1][0] + b[i], dp[i - 1][1]);
    }

    cout << max(dp[n][0], dp[n][1]) << endl;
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
