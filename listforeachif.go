package piscine

func ListForEachIf(l *List, f func(*NodeL), cond func(*NodeL) bool) {
	current := l.Head
	for current != nil {
		if cond(current) {
			f(current)
		}
		current = current.Next
	}
}

// Example condition: checks if node contains a positive integer
func IsPositiveNode(node *NodeL) bool {
	switch v := node.Data.(type) {
	case int:
		return v > 0
	default:
		return false
	}
}

// Example condition: checks if node contains a non-numeric value
func IsAlNode(node *NodeL) bool {
	switch node.Data.(type) {
	case int, float32, float64, byte:
		return false
	default:
		return true
	}
}
