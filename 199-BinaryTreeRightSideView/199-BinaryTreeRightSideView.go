// Last updated: 27.12.2026, 23:13:33
/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */
func rightSideView(root *TreeNode) []int {

    if root == nil {
        return []int{}
    }
    
    answer := []int{}
    stack := []*TreeNode{root}
    var tmp *TreeNode
    for len(stack) > 0 {
        l := len(stack)

        answer = append(answer, stack[l - 1].Val)

        for range l {
            tmp = stack[0]
            stack = stack[1:]
            if tmp.Left != nil{
                stack = append(stack, tmp.Left)
            }
            if tmp.Right != nil {
                stack = append(stack, tmp.Right)
            }

        }
    } 



    return answer
}