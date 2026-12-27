// Last updated: 27.12.2026, 23:11:33
/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */
func pathSum(root *TreeNode, targetSum int) int {
    var dfs func (node *TreeNode)
    count := 0
    sum := 0
    set := map[int]int{}
    dfs = func(node *TreeNode){
        if node == nil {
            return
        }

        sum += node.Val

        if sum == targetSum {
            count++
        }

        count += set[sum - targetSum]

        set[sum]++

        dfs(node.Left)
        dfs(node.Right)
        set[sum]--
        sum -= node.Val
        

    } 

    dfs(root)

    return count
}