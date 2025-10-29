package piscine

type NodeII struct {
	Data int
	Next *NodeI
}

// SortListInsert inserts a new node into a sorted linked list
func SortListInsert(l *NodeI, data_ref int) *NodeI {
	newNode := &NodeI{Data: data_ref}

	// Case: empty list or new node should be the new head
	if l == nil || data_ref < l.Data {
		newNode.Next = l
		return newNode
	}

	// Traverse the list to find the correct position
	current := l
	for current.Next != nil && current.Next.Data < data_ref {
		current = current.Next
	}

	// Insert the new node
	newNode.Next = current.Next
	current.Next = newNode

	return l
}
