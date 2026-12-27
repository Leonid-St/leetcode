// Last updated: 27.12.2026, 23:07:24
func maxOperations(nums []int, k int) int {
    //n -> complement
    m := make(map[int]int,len(nums))
    count := 0
    var complement int
    for _,n := range nums {
        complement = k - n
        if c := m[complement]; c > 0 {
            m[complement]--
            count++
        } else {
            m[n]++
        }
        
    }

    return count
}