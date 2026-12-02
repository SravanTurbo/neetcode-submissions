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
	sort.Slice(intervals, func(i, j int) bool {
		return intervals[i].start < intervals[j].start
	})

	fmt.Println(intervals)

	n := len(intervals)
	for i:=0; i<n-1; i++ {
		if intervals[i].end > intervals[i+1].start {
			return false
		}
	}

	return true
}
