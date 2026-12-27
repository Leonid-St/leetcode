// Last updated: 27.12.2026, 23:13:29
/**
 * Definition for singly-linked list.
 * type ListNode struct {
 *     Val int
 *     Next *ListNode
 * }
 */
func removeElements(head *ListNode, val int) *ListNode {

    myHead :=  &ListNode{}
    copy := myHead
    for head != nil {
        if head.Val != val {
            myHead.Next = head
            myHead = myHead.Next
        }

        head = head.Next 
    }

    myHead.Next = nil

    return copy.Next
}