// Last updated: 27.12.2026, 23:14:27
/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */
func isSymmetric(root *TreeNode) bool {
    var isMirror func(left, right  *TreeNode) bool

    isMirror = func(left, right *TreeNode) bool {
        if left == nil && right == nil {
            return true
        }

        if left == nil || right == nil{
            return false
        }

        return left.Val == right.Val &&
         isMirror(left.Left,right.Right) && 
         isMirror(left.Right, right.Left)
    }

    return isMirror(root.Left, root.Right)
}