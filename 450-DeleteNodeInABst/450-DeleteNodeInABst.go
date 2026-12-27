// Last updated: 27.12.2026, 23:11:24
/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */
var isDeleted = false
func deleteNode(root *TreeNode, key int) *TreeNode {
    if isDeleted || root == nil {
        return root
    }
    // алгоритм удаления такой что 
    // 1) мы идем по дереву и ищем удаляемую ноду
    // 2) if root.Val == key тогда  запускаем процес удаления
    // который включает в себя либо 
    // - либо мгновенная замена
    // поиск предшественика либо поиск потомка если есть и левое и правое поддерево- 
    // 
    // если у удаляемой node есть правое дерево но нету левого 
    //  то просто заменяем текущую ноду на правое дерево
    //   если есть левое но нету праваого то меняем текущую ноду на левую
    //
    // поиск предшественика заключается в том что мы от ноды идем
    // один раз влево и потом до упора вправо 
    // 
    // поиск потомка заключается в том что мы идем один раз право 
    // и до упора влево 
    //
    // после нахождения нужной ноды для подмены - меняем leaf на текущую
    // удаляем leaf

    head := &root
    // поиск по ключу в bst
    for *head != nil && (*head).Val != key {
        if (*head).Val < key{
            head = &(*head).Right
        } else {
            head = &(*head).Left  
        }
    }

    if *head == nil {
        return root
    }

    if (*head).Left == nil {
        *head = (*head).Right
    } else if (*head).Right == nil {
        *head = (*head).Left
    } else {
        successor := findSuccessor(head)
        (*head).Val = (*successor).Val
        (*successor) = (*successor).Right
    }

    return root
}

func findSuccessor(node **TreeNode) **TreeNode {
    head := &(*node).Right

    for (*head).Left != nil {
        head = &(*head).Left
    }

    return head
}
// func findPredecessor(node *TreeNode) *TreeNode {
//     node = node.Left
//     for node.Right != nil {
//         node = node.Right
//     }
    
//     return node
// }