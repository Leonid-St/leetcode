// Last updated: 27.12.2026, 23:14:24
/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */
func maxDepth(root *TreeNode) int {
    var dfs func(node *TreeNode, depth int) int
    dfs = func(node *TreeNode, depth int) int {
        if node == nil {
            return depth
        }

        depth++

        var depthL int
        if node.Left != nil {
           depthL =  dfs(node.Left, depth)

        }
        var depthR int
        if node.Right != nil {
            depthR = dfs(node.Right, depth)
        }
        if depthR > depth {
                depth = depthR
        }
        if depthL > depth {
                depth = depthL
        }
        
        return depth

    }

    return dfs(root,0)
}