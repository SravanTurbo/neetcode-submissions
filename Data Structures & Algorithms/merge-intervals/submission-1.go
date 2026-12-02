/*
start: 12:23pm
idea: sort by start time and merge overlapping checking boundary condition
t: O(nlogn) s:O(n)
end: 12:44pm
*/

func merge(intervals [][]int) [][]int {
	if len(intervals) == 0 {
		return nil
	}

	sort.Slice(intervals, func(i, j int) bool {
		return intervals[i][0] < intervals[j][0]
	})

	result := [][]int{}

	curStart := intervals[0][0]
	lastEnd  := intervals[0][1]

	for i := 1; i < len(intervals); i++ {
		start := intervals[i][0]
		end   := intervals[i][1]

		if start <= lastEnd {
			lastEnd = max(lastEnd, end)
			continue
		} else {
			result = append(result, []int{curStart, lastEnd})
			curStart = start
			lastEnd  = end
		}

	}

	result = append(result, []int{curStart, lastEnd})

	return result
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
