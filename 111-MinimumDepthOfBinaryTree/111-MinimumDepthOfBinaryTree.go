// Last updated: 27.12.2026, 23:14:17
/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */
func minDepth(root *TreeNode) int {
    if root == nil {
        return 0
    }
    stack := []*TreeNode{root}
    height := 0

    for len(stack) > 0 {
        height++
        for _, n:= range stack[:] {
            if n.Left == nil && n.Right == nil {
                return height
            }
            stack = stack[1:]
            if n.Left != nil {
                stack = append(stack, n.Left)
            }
            if n.Right != nil {
                stack = append(stack, n.Right)
            }

        }

        
    }

    return height
}