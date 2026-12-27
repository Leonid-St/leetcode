// Last updated: 27.12.2026, 23:14:21
/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */
func sortedArrayToBST(nums []int) *TreeNode {
    if len(nums) == 0 {
        return nil
    }

    var builder func(left, right int) *TreeNode

    builder = func(left, right int) *TreeNode {
        if left > right {
            return nil
        }

        mid := left + (right - left) / 2  

        node := &TreeNode{Val:nums[mid]}

        node.Left = builder(left, mid - 1)
        node.Right = builder(mid + 1, right)

        return node
    } 
    
    return builder(0, len(nums) - 1)
}