package piscine

func ListReverse(l *List) {
	var prev *NodeL
	current := l.Head
	l.Tail = l.Head // After reversal, the current head becomes the tail

	for current != nil {
		next := current.Next
		current.Next = prev
		prev = current
		current = next
	}

	l.Head = prev // Set new head
}
