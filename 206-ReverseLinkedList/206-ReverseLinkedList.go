// Last updated: 27.12.2026, 23:13:23
/**
 * Definition for singly-linked list.
 * type ListNode struct {
 *     Val int
 *     Next *ListNode
 * }
 */
func reverseList(head *ListNode) *ListNode {

    var prev *ListNode

    for head != nil {
        tmp := head.Next
        head.Next = prev
        prev = head
        head = tmp
    }

    return prev
}