package piscine

type TreeNode struct {
    Data  string
    Left  *TreeNode
    Right *TreeNode
}

func BTreeInsertData(root *TreeNode, data string) *TreeNode {
    if root == nil {
        return &TreeNode{
            Data: data,
        }
    }
    if data < root.Data {
        root.Left = BTreeInsertData(root.Left, data)
    } else {
        root.Right = BTreeInsertData(root.Right, data)
    }
    return root
}

