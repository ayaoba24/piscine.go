package piscine

func ListMerge(l1 *List, l2 *List) {
	if l2.Head == nil {
		// Nothing to merge
		return
	}
	if l1.Head == nil {
		// If l1 is empty, l2 becomes l1
		l1.Head = l2.Head
		l1.Tail = l2.Tail
	} else {
		// Append l2 to the end of l1
		l1.Tail.Next = l2.Head
		l1.Tail = l2.Tail
	}
	// Optional: clear l2 to prevent accidental use
	l2.Head = nil
	l2.Tail = nil
}
