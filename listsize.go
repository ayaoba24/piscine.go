package piscine

type Element struct {
	Data interface{}
	Next *Element
}

type LinkedList struct {
	Head *Element
	Tail *Element
}

func ListSize(l *LinkedList) int {
	count := 0
	current := l.Head

	for current != nil {
		count++
		current = current.Next
	}

	return count
}

