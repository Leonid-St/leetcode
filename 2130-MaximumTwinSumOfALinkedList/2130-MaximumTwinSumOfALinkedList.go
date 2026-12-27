// Last updated: 27.12.2026, 23:06:36
/**
 * Definition for singly-linked list.
 * type ListNode struct {
 *     Val int
 *     Next *ListNode
 * }
 */
func pairSum(head *ListNode) int {
    if head.Next.Next == nil {
        return head.Next.Val + head.Val
    }


    slow, fast := head, head 
    for fast != nil && fast.Next != nil {
        slow = slow.Next

        fast = fast.Next.Next
    }

    var prev, tmp *ListNode
    copyHead := slow

    for copyHead != nil {
        tmp = copyHead.Next
        copyHead.Next = prev
        prev = copyHead
        copyHead = tmp
    }  
    copyHead = head
    reverseHead := prev 

    max :=0
    for reverseHead != nil {
        if copyHead.Val + reverseHead.Val > max {
            max = copyHead.Val + reverseHead.Val
        }
        copyHead = copyHead.Next
        reverseHead = reverseHead.Next
    }

    return max
}