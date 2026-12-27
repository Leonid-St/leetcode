// Last updated: 27.12.2026, 23:12:28
/**
 * Definition for singly-linked list.
 * type ListNode struct {
 *     Val int
 *     Next *ListNode
 * }
 */
func oddEvenList(head *ListNode) *ListNode {
    headEven := &ListNode{}
    MyHead := headEven
    headOdd := &ListNode{}
    copyHeadOdd :=headOdd
    for head != nil {
        headEven.Next = head
        headEven = headEven.Next

        head = head.Next
        if head == nil {
            break
        }

        headOdd.Next = head
        headOdd = headOdd.Next

        head = head.Next
    }

    headEven.Next = copyHeadOdd.Next
    headOdd.Next = nil

    return MyHead.Next
}