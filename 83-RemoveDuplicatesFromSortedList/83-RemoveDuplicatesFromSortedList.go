// Last updated: 27.12.2026, 23:14:41
/**
 * Definition for singly-linked list.
 * type ListNode struct {
 *     Val int
 *     Next *ListNode
 * }
 */
func deleteDuplicates(head *ListNode) *ListNode {
    if head == nil {
        return head
    }
    // 1 1 1 2 2 3 3
    // 1 2 3
    unic := head
    myHead := head
    for myHead != nil {
        if myHead.Val != unic.Val {
            unic.Next = myHead
            unic = unic.Next
        }
        
        myHead = myHead.Next

    }

    unic.Next = nil

    return head
}