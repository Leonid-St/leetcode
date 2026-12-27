// Last updated: 27.12.2026, 23:16:48
/**
 * Definition for singly-linked list.
 * type ListNode struct {
 *     Val int
 *     Next *ListNode
 * }
 */
func addTwoNumbers(l1 *ListNode, l2 *ListNode) *ListNode {

    if l1.Next == nil && l2.Next == nil {
        if l1.Val == 0 && l2.Val == 0 {
            return &ListNode {
                Val:0,
            }
        }

    }
    dummy := &ListNode{}
    dummyHead := dummy
    mem := 0
    // 1 8 8
    // 8 8 1
    // 9 6 10
    for l1 != nil || l2 != nil || mem != 0 {
        sum := 0 
        if l1 != nil {
            sum += l1.Val
        }
        if l2 != nil {
            sum += l2.Val
        }
        if mem != 0 {
            sum += mem
        }
        mem = 0
        if sum >= 10 {
            mem = 1
            sum = sum - 10
        }
        dummy.Next = &ListNode{
            Val:sum,
        }
        if l1 != nil {
            l1 = l1.Next
        }
        if l2 != nil {
            l2 = l2.Next
        }
        dummy = dummy.Next
    }

    return dummyHead.Next



    // }
    // n1 := 0
    // dec := 1
    // for l1 != nil {
    //     n1 += l1.Val * dec
    //     l1 = l1.Next
    //     dec *= 10
    // }

    // n2 := 0
    // dec = 1
    // for l2 != nil {
    //     n2 += l2.Val * dec
    //     l2 = l2.Next
    //     dec *= 10
    // }

    // dec = 10
    // n3 := n2 + n1
    // digits := []int{}
    
    // for n3 > 0 {
    //     digit := n3 % 10
    //     digits = append(digits, digit)
    //     n3 = n3 / 10
    // } 
    // var dummy = &ListNode{}
    // h := dummy
    // for _, d := range digits {
    //     dummy.Next = &ListNode {
    //         Val:d,
    //     }
    //     dummy = dummy.Next
    // }
    // return h.Next


}