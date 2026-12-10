/**
 * Definition for singly-linked list.
 * type ListNode struct {
 *     Val int
 *     Next *ListNode
 * }
 */

/*
start: 10:03pm
idea: dummy, prevGroupEnd with prev pointing to nextGroupStart
t: O(n) s: O(1)
end: 11:46pm
*/

func reverseKGroup(head *ListNode, k int) *ListNode {
	dummy := &ListNode{Next : head}
	prevGroupEnd := dummy

	for {
		kth := prevGroupEnd
		for i := 0; i < k && kth != nil ; i++ {
			kth = kth.Next
		}

		if kth == nil {
			break
		}

		groupStart := prevGroupEnd.Next
		nextGroupStart := kth.Next

		prev := nextGroupStart
		curr := groupStart

		for curr != nextGroupStart {
			next := curr.Next
			curr.Next = prev
			prev = curr
			curr = next
		}

		prevGroupEnd.Next = kth
		prevGroupEnd = groupStart
	}

	return dummy.Next
}
