package piscine

func CompStr(a, b interface{}) bool {
	return a == b
}

// ListFind returns a pointer to the data of the first node matching ref using comp
func ListFind(l *List, ref interface{}, comp func(a, b interface{}) bool) *interface{} {
	current := l.Head
	for current != nil {
		if comp(current.Data, ref) {
			return &current.Data
		}
		current = current.Next
	}
	return nil
}
