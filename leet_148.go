package main

func sortList148(head *ListNode) *ListNode {
	return findMiddleSort(head, nil)
}

func findMiddleSort(head, last *ListNode) *ListNode {
	if head == nil {
		return head
	}

	if head.Next == last {
		head.Next = nil
		return head
	}

	mid := head
	end := head
	for end != last {
		mid = mid.Next
		end = end.Next
		if end != last {
			end = end.Next
		}
	}

	return findMiddleMerge(findMiddleSort(head, mid), findMiddleSort(mid, last))
}

func findMiddleMerge(h1, h2 *ListNode) *ListNode {
	return mergeTwoLists21(h1, h2)
}
