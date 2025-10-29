package piscine

type NodeL struct {
	Data interface{}
	Next *NodeL
}

type List struct {
	Head *NodeL
	Tail *NodeL
}

func ListPushBack(l *List, data interface{}) {
	newNode := &NodeL{Data: data}

	// If the list is empty, the new node becomes both Head and Tail
	if l.Head == nil {
		l.Head = newNode
		l.Tail = newNode
	} else {
		// Otherwise, append it to the end and update Tail
		l.Tail.Next = newNode
		l.Tail = newNode
	}
}
