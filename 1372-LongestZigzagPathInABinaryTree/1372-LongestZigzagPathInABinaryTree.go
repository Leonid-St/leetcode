// Last updated: 27.12.2026, 23:08:22
/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */
func longestZigZag(root *TreeNode) int {
    var dfs func(node *TreeNode, dir bool, count int) 
    answer := 0
    dfs = func(node *TreeNode, dir bool, count int){
        if node == nil {
            return
        }
        count++
        if count > answer {
            answer = count 
        }

        if dir {
            dfs(node.Left, false, count)
            dfs(node.Right, true, 1)
        } else {
            dfs(node.Right, true , count)
            dfs(node.Left, false, 1)
        }
    }

    dfs(root, true, 0) 

    dfs(root, false, 0) 

    return answer - 1
}