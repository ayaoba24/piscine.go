package piscine

func SortedListMerge(n1 *NodeI, n2 *NodeI) *NodeI {
	// Initialize a dummy node to simplify merging
	dummy := &NodeI{}
	current := dummy

	// Traverse both lists, always adding the smaller node to the merged list
	for n1 != nil && n2 != nil {
		if n1.Data <= n2.Data {
			current.Next = n1
			n1 = n1.Next
		} else {
			current.Next = n2
			n2 = n2.Next
		}
		current = current.Next
	}

	// Attach any remaining nodes from n1 or n2
	if n1 != nil {
		current.Next = n1
	} else if n2 != nil {
		current.Next = n2
	}

	// Return the head of the merged list
	return dummy.Next
}
