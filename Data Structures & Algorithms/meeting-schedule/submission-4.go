/**
 * Definition of Interval:
 * type Interval struct {
 *    start int
 *    end   int
 * }
 */

/*
start: 12:04pm
idea: sort by start
t: O(nlogn) s: O(1)
end: 12:11pm
*/

func canAttendMeetings(intervals []Interval) bool {
	if len(intervals) == 0 {
		return true
	}

	sort.Slice(intervals, func(i, j int) bool {
		return intervals[i].start < intervals[j].start
	})

	lastEnd := intervals[0].end

	for i:=1; i<len(intervals); i++ {
		if intervals[i].start < lastEnd {
			return false
		}

		lastEnd = max(lastEnd, intervals[i].end)
	}

	return true
}
