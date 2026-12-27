// Last updated: 27.12.2026, 23:06:40
/**
 * Definition for singly-linked list.
 * type ListNode struct {
 *     Val int
 *     Next *ListNode
 * }
 */
func deleteMiddle(head *ListNode) *ListNode {
    if head.Next == nil {
        return nil
    }

    if head.Next.Next == nil {
        head.Next = nil

        return head
    }

    prev, slow, fast := &ListNode{}, head, head
    for fast != nil && fast.Next != nil {
        prev = slow
        slow = slow.Next
        fast = fast.Next.Next
    }

    prev.Next = slow.Next
    
    return head
}