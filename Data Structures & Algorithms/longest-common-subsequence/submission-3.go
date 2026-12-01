/*
start: 2:00pm
idea: dp top down with memoization - recursion
t: O(m*n) - every (i,j) is computed only once
s: O(m*n)
end: 2:20pm
*/

func longestCommonSubsequence(text1 string, text2 string) int {
	m, n := len(text1), len(text2)
	if m == 0 || n == 0 {
		return 0
	}

	memo := make([][]int, m+1)
	for r := range memo {
		memo[r] = make([]int, n+1)
		for c := range memo[r] {
			memo[r][c] = -1
		}
	}

	var dfs func(i, j int) int
	dfs = func(i, j int) int {
		if i == m || j == n {
			return 0
		}

		if memo[i][j] != -1 {
			return memo[i][j]
		}

		if text1[i] == text2[j] {
			memo[i][j] = 1 + dfs(i+1, j+1)
		} else {
			memo[i][j] = max(dfs(i+1, j), dfs(i, j+1))
		}
		return memo[i][j]
	}

	return dfs(0,0)
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
