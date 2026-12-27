// Last updated: 27.12.2026, 23:14:46
/**
 * Definition for singly-linked list.
 * type ListNode struct {
 *     Val int
 *     Next *ListNode
 * }
 */
func deleteDuplicates(head *ListNode) *ListNode {
    // 1 1 1 2 2 3 4 5 5 6
    // 3 4 6
    unic := &ListNode{}
    myHead := head 
    counts := map[int]int{}

    for myHead != nil {
       counts[myHead.Val]++
       myHead = myHead.Next
    }

    myHead = head 

    resultHead := unic

    for myHead != nil {
        if counts[myHead.Val] == 1 {
            unic.Next = myHead
            unic = unic.Next
        }

        myHead = myHead.Next
    }

    unic.Next = nil

    return resultHead.Next
}