/*
 * Problem link: https://codeforces.com/problemset/problem/698/A
 * Problem name: A. Vacations
 * Saved at: 2026-12-24 13:37:43 +02:00
 * Notes: simple 2D array dynamic programming problem. (needs a revision)
 * Thinking time: 30 mins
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

    vector<int> arr(n + 1);
    vector<vector<int>> dp(n + 1, vector<int>(3));

    for (int i = 1; i <= n; i++)
    {

        cin >> arr[i];
    }

    for (int i = 1; i <= n; i++)
    {

        for (int j = 0; j < 3; j++)
        {

            if (j == 0)
            {

                dp[i][j] = min(dp[i - 1][2], min(dp[i - 1][0], dp[i - 1][1])) + 1;
            }
            else if (j == 1)
            {

                if (arr[i] == 1 || arr[i] == 3)
                {

                    dp[i][j] = min(dp[i - 1][0], dp[i - 1][2]);
                }
                else
                {

                    dp[i][j] = min(dp[i - 1][2], min(dp[i - 1][0], dp[i - 1][1])) + 1;
                }
            }
            else
            {

                if (arr[i] == 2 || arr[i] == 3)
                {

                    dp[i][j] = min(dp[i - 1][0], dp[i - 1][1]);
                }
                else
                {

                    dp[i][j] = min(dp[i - 1][2], min(dp[i - 1][0], dp[i - 1][1])) + 1;
                }
            }
        }
    }

    cout << min(dp[n][0], min(dp[n][1], dp[n][2])) << endl;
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
