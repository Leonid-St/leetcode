// Last updated: 27.12.2026, 23:10:02
/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */
func searchBST(root *TreeNode, val int) *TreeNode {
    if root == nil {
        return nil
    }
    var dfs func(node *TreeNode) *TreeNode
    dfs = func(node *TreeNode) *TreeNode {
        if node == nil {
            return nil
        }

        if node.Val == val {
            return node
        }
        
        if node.Val > val {
            return dfs(node.Left)
        } 

        return dfs(node.Right)
    }

    return dfs(root)
}