package main

import "fmt"

// TreeNode is a binary search tree node.
type TreeNode struct {
	Val         int
	Left, Right *TreeNode
}

// TwoSum reports whether two distinct nodes in the BST sum to target.
// Inorder flattens the BST to a sorted slice; converging two pointers do
// the pair search — the sorted-array technique transplanted onto a tree.
func TwoSum(root *TreeNode, target int) bool {
	vals := []int{}
	var inorder func(n *TreeNode)
	inorder = func(n *TreeNode) {
		if n == nil {
			return
		}
		inorder(n.Left)
		vals = append(vals, n.Val)
		inorder(n.Right)
	}
	inorder(root)
	for l, r := 0, len(vals)-1; l < r; {
		s := vals[l] + vals[r]
		switch {
		case s == target:
			return true
		case s < target:
			l++
		default:
			r--
		}
	}
	return false
}

func tn(v int, l, r *TreeNode) *TreeNode { return &TreeNode{Val: v, Left: l, Right: r} }

func main() {
	root := tn(5, tn(3, tn(2, nil, nil), tn(4, nil, nil)), tn(6, nil, tn(7, nil, nil)))
	fmt.Println(TwoSum(root, 9), TwoSum(root, 28))
}
