/*
 * Problem link: https://codeforces.com/contest/1418/problem/C
 * Problem name: C. Mortal Kombat Tower
 * Saved at: 2026-12-24 19:50:55 +02:00
 * Notes: Simpe 2D dynamic programming problem.
 * Thinking time: 15 mins
 * Implementation time: 7 mins
 */

// Generated at: 2026-12-24 19:43:05 +02:00
// I'm so normal.

#include <bits/stdc++.h>
using namespace std;

void testCase()
{

    int n;
    cin >> n;

    vector<int> arr(n + 1);
    vector<vector<int>> dp(n + 1, vector<int>(2));

    for (int i = 1; i <= n; i++)
    {

        cin >> arr[i];
    }

    dp[1][0] = (arr[1] == 1);
    dp[1][1] = (arr[1] == 1);

    for (int i = 2; i <= n; i++)
    {

        if (i == 2)
        {

            dp[i][0] = dp[i - 1][1];
        }
        else
        {

            dp[i][0] = min(dp[i - 1][1], dp[i - 2][1]);
        }
        dp[i][1] = min(dp[i - 1][0], dp[i - 2][0] + arr[i - 1]) + (arr[i] == 1);
    }

    cout << min(dp[n][0], dp[n][1]) << endl;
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
