/*
start: 6:30pm
idea: dp bottom up
t: O(n) s: O(1)
end: 6:36
*/

func rob(nums []int) int {
	n := len(nums)

    if n == 0 {
		return 0
	}

	prev2, prev1 := 0, nums[0]
	for i:=2; i<=n; i++ {
		temp := prev1
		prev1 = max(prev1, prev2 + nums[i-1])
		prev2 = temp
	}

	return prev1
}
