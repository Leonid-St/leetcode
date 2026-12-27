// Last updated: 27.12.2026, 23:09:33
/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */
func leafSimilar(root1 *TreeNode, root2 *TreeNode) bool {
    leafArray1, leafArray2 := []int{}, []int{}
    var dfs func(node *TreeNode)
    dfs = func(node *TreeNode) {
        if node == nil {
            return 
        }

        if node.Left == nil && node.Right == nil {
            leafArray1 = append(leafArray1, node.Val)
            return
        }
        dfs(node.Left)
        dfs(node.Right)
    }

    dfs(root1)

    dfs = func(node *TreeNode) {
        if node == nil {
            return 
        }
        if node.Left == nil && node.Right == nil {
            leafArray2 = append(leafArray2, node.Val)
            return
        }
        dfs(node.Left)
        dfs(node.Right)
    }

    dfs(root2)

    if len(leafArray1) != len(leafArray2){
        return false
    }
    for i, n := range  leafArray1{
        if leafArray2[i] != n {
            return false
        }
    }


    return true
}
