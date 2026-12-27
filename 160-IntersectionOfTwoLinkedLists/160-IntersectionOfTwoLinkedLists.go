// Last updated: 27.12.2026, 23:13:43
/**
 * Definition for singly-linked list.
 * type ListNode struct {
 *     Val int
 *     Next *ListNode
 * }
 */
func getIntersectionNode(headA, headB *ListNode) *ListNode {

    visit := map[*ListNode]struct{}{}

    for headA != nil || headB != nil {

        if headA != nil {
            if _, ok := visit[headA]; ok {
                return headA
            }

            visit[headA]= struct{}{}

            if headA.Next != nil {
                headA = headA.Next
            } else {
                headA = nil
            } 
        }

        if headB != nil {
            if _, ok := visit[headB]; ok {
                return headB
            } 

            visit[headB] = struct{}{}


            if headB.Next != nil {
                headB = headB.Next
            } else {
                headB = nil
            }
        }



    }

    return nil
}