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

	memo := make(map[[2]int]int) //O(m*n)

	var dfs func(i, j int) int
	dfs = func(i, j int) int {
		if i == m || j == n {
			return 0
		}

		if val, ok := memo[[2]int{i, j}]; ok {
			return val
		}

		if text1[i] == text2[j] {
			memo[[2]int{i,j}] = 1 + dfs(i+1, j+1)
			return memo[[2]int{i,j}]
		}

		memo[[2]int{i,j}] = max(dfs(i+1, j), dfs(i, j+1))
		return memo[[2]int{i,j}]
	}

	return dfs(0,0)
}
