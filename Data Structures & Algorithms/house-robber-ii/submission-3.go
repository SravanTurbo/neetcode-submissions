/*
start: 6:36pm
idea: dp bottom up 
t: O(n) s: O(1)
end: 6:49pm
*/

func rob(nums []int) int {
	n := len(nums)
	if n == 0 {
		return 0
	}

	maxRob := 0

    prev2 := 0
	prev1 := nums[0]
	for i:=1; i<n-1; i++ {
		temp := prev1
		prev1 = max(prev1, prev2 + nums[i])
		prev2 = temp
	}
	maxRob = max(maxRob, prev1)

	if n == 1 {
		return maxRob
	}

	prev2 = 0
	prev1 = nums[1]
	for i:=2; i<n; i++ {
		temp := prev1
		prev1 = max(prev1, prev2 + nums[i])
		prev2 = temp
	}
	maxRob = max(maxRob, prev1)

	return maxRob
}
