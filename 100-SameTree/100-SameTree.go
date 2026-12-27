// Last updated: 27.12.2026, 23:14:31
/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */
func isSameTree(p *TreeNode, q *TreeNode) bool {

    // var check func ( a,b *TreeNode ) bool

    // check  = func ( a,b *TreeNode ) bool {

    // }

    if p == nil && q == nil {
        return true
    }

    if p == nil && q !=nil || p != nil && q == nil || p.Val != q.Val {
        return false
    }

    return isSameTree(p.Left,q.Left) && isSameTree(p.Right, q.Right)
}