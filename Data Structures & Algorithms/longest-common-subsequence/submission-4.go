/*
start: 4:30pm
idea: dp bottom up
t: O(m*n) - every cell is computed once in 2d matrix
s: O(m*n) - 
end: 
*/

func longestCommonSubsequence(text1 string, text2 string) int {
	m, n := len(text1), len(text2)
	if m == 0 && n == 0 {
		return 0
	}

	dp := make([][]int, m+1) //m+1th row is 0 //O(m*n)
	for r := range dp {
		dp[r] = make([]int, n+1) //n+1th col is also 0
	}

	for i:=m-1; i>=0; i-- {
		for j:=n-1; j>=0; j-- {
			if text1[i] == text2[j] {
				dp[i][j] = 1 + dp[i+1][j+1]
			} else {
				dp[i][j] = max(dp[i+1][j], dp[i][j+1])
			}
		}
	}

	return dp[0][0]
}
