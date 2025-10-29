package piscine

// Define the node structure for the linked list
type NodeL struct {
	Data interface{}
	Next *NodeL
}

// Define the list structure containing the head and tail pointers
type List struct {
	Head *NodeL
	Tail *NodeL
}

// ListSize returns the number of elements in the linked list l
func ListSize(l *List) int {
	count := 0
	current := l.Head

	for current != nil {
		count++
		current = current.Next
	}
	return count
}
