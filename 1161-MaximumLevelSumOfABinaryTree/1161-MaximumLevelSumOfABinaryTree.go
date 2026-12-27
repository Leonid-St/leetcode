// Last updated: 27.12.2026, 23:09:04
/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */
func maxLevelSum(root *TreeNode) int {
    max, sum := root.Val, root.Val 
    level, tmpLevel := 1, 1
    
    if root.Left == nil && root.Right == nil {
        return level
    }

    stack := []*TreeNode{}

    if root.Left != nil {
       stack = append(stack,root.Left ) 
    }
    if root.Right != nil {
       stack = append(stack,root.Right ) 
    }       
    var node *TreeNode
    var l int
    for len(stack) > 0 {

        sum, tmpLevel = 0 , tmpLevel + 1

        for _, n := range stack {
            sum += n.Val
        } 

        if sum > max {
            max = sum
            level = tmpLevel
        }

        l = len(stack)
        
        for range l {

            node = stack[0]

            stack = stack[1:] 

            if node.Left != nil {
                stack = append(stack, node.Left ) 
            }

            if node.Right != nil {
                stack = append(stack, node.Right ) 
            }  

        }


    } 

    return level
}