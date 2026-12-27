// Last updated: 27.12.2026, 23:08:06
/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */
func goodNodes(root *TreeNode) int {
    var dfs func (node *TreeNode, max int)
    count := 0
    dfs = func (node *TreeNode, max int) {
        if node == nil {
            return 
        }
        if node.Val >= max {
            max = node.Val
            count++
        }
        dfs(node.Left, max)
        dfs(node.Right, max)
    }

    dfs(root, root.Val)

    return count
}