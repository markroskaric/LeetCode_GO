package main

import (
	"fmt"

	tree "LeetCode75/leetcode/tree"
)

func main() {
	root := &tree.TreeNode{
		Val: 1,
		Left: &tree.TreeNode{
			Val: 7,
			Left: &tree.TreeNode{
				Val: 7,
			},
			Right: &tree.TreeNode{
				Val: -8,
			},
		},
		Right: &tree.TreeNode{
			Val: 0,
		},
	}

	fmt.Println(maxLevelSum(root))
}

func maxLevelSum(root *tree.TreeNode) int {
	lvl := 0
	min_lvl_so_far := 0
	max_sum_so_fat := 0
	q := []*tree.TreeNode{root}

	for len(q) > 0 {
		lvl++
		currSum := 0
		n := len(q)
		for n > 0 {
			node := q[0]
			q = q[1:]
			currSum += node.Val
			if node.Left != nil {
				q = append(q, node.Left)
			}
			if node.Right != nil {
				q = append(q, node.Right)
			}
			n--
		}
		if max_sum_so_fat < currSum {
			max_sum_so_fat = currSum
			min_lvl_so_far = lvl
		}
	}
	return min_lvl_so_far
}
