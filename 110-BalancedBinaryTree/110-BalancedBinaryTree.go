// Last updated: 27.12.2026, 23:14:20
/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */
func isBalanced(root *TreeNode) bool {

    if root == nil {
        return true
    }


    var height func(node *TreeNode) int    
    height = func(node *TreeNode) int {
        if node == nil {
            return 0
        }

        leftHeight  := height(node.Left)
        if leftHeight == -1 {
            return -1
        }

        rightHeight := height(node.Right)
        if rightHeight == -1 {
            return -1
        }

        if abc(leftHeight - rightHeight) > 1 {
            return -1
        }

        return max(leftHeight, rightHeight) + 1

    }

    return height(root) != -1
}

func abc(a int) int {
   
    if a < 0 {
        return - a
    }

    return a
}

func max(a, b int) int {
    if a < b {
        return b
    } 

    return a
}