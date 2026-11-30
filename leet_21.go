package main

func mergeTwoLists21(list1 *ListNode, list2 *ListNode) *ListNode {
	if list1 == nil {
		return list2
	}
	if list2 == nil {
		return list1
	}

	head := list1
	newLine := list1
	if list1.Val <= list2.Val {
		newLine = list1
		list1 = list1.Next
	} else {
		head = list2
		newLine = list2
		list2 = list2.Next
	}

	for {
		if list1 == nil {
			newLine.Next = list2
			break
		}
		if list2 == nil {
			newLine.Next = list1
			break
		}

		if list1.Val <= list2.Val {
			newLine.Next = list1
			list1 = list1.Next
			newLine = newLine.Next
		} else {
			newLine.Next = list2
			list2 = list2.Next
			newLine = newLine.Next
		}
	}

	return head
}
