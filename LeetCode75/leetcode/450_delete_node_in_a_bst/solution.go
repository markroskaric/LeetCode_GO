package main

import (
	"fmt"

	tree "LeetCode75/leetcode/tree"
)

func main() {
	root := &tree.TreeNode{
		Val: 5,
		Left: &tree.TreeNode{
			Val: 3,
			Left: &tree.TreeNode{
				Val: 2,
			},
			Right: &tree.TreeNode{
				Val: 4,
			},
		},
		Right: &tree.TreeNode{
			Val:   6,
			Right: &tree.TreeNode{Val: 7},
		},
	}

	fmt.Println(deleteNode(root, 3))
}

func deleteNode(root *tree.TreeNode, key int) *tree.TreeNode {
	if root == nil {
		return root
	} else if root.Val < key {
		root.Right = deleteNode(root.Right, key)
	} else if root.Val > key {
		root.Left = deleteNode(root.Left, key)
	} else {
		if root.Left == nil && root.Right == nil {
			return nil
		} else if root.Left == nil {
			return root.Right
		} else if root.Right == nil {
			return root.Left
		} else {
			root.Val = findMin(root.Right)
			root.Right = deleteNode(root.Right, root.Val)
		}
	}
	return root
}

func findMin(node *tree.TreeNode) int {
	minVal := node.Val
	for node != nil {
		if node.Val < minVal {
			minVal = node.Val
		}
		node = node.Left
	}
	return minVal
}
