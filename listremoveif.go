package piscine

func ListRemoveIf(l *List, data_ref interface{}) {
	// Remove all matching nodes at the head
	for l.Head != nil && l.Head.Data == data_ref {
		l.Head = l.Head.Next
	}

	// If list is empty after removing head nodes
	if l.Head == nil {
		l.Tail = nil
		return
	}

	// Remove matching nodes after the head
	prev := l.Head
	current := l.Head.Next
	for current != nil {
		if current.Data == data_ref {
			prev.Next = current.Next
			current = current.Next
		} else {
			prev = current
			current = current.Next
		}
	}

	// Update tail
	l.Tail = prev
}
