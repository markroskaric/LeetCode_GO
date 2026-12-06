package main

import (
	"fmt"

	tree "LeetCode75/leetcode/tree"
)

func main() {
	node1 := &tree.TreeNode{Val: 1}
	node3 := &tree.TreeNode{Val: 3}
	node7 := &tree.TreeNode{Val: 7}
	node2 := &tree.TreeNode{
		Val:   2,
		Left:  node1,
		Right: node3,
	}

	root := &tree.TreeNode{
		Val:   4,
		Left:  node2,
		Right: node7,
	}

	fmt.Println(searchBST(root, 2))
}

func searchBST(root *tree.TreeNode, val int) *tree.TreeNode {
	cur := root
	for cur != nil {
		if cur.Val == val {
			return cur
		} else if val < cur.Val {
			cur = cur.Left
		} else {
			cur = cur.Right
		}
	}
	return nil
}
