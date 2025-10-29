package piscine

func BTreeApplyInorder(root *TreeNode, f func(...interface{}) (int, error)) {
	if root == nil {
		return
	}

	// Traverse left subtree first
	BTreeApplyInorder(root.Left, f)

	// Apply the function to current node's data
	f(root.Data)

	// Traverse right subtree
	BTreeApplyInorder(root.Right, f)
}
