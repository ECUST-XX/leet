package main

func mergeKLists(lists []*ListNode) *ListNode {
	if len(lists) == 0 {
		return nil
	}
	if len(lists) == 1 {
		return lists[0]
	}

	res := lists[0]
	for i := 1; i < len(lists); i++ {
		res = mergeTwoLists21(res, lists[i])
	}

	return res
}
