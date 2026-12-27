// Last updated: 27.12.2026, 23:10:24
func findLength(nums1 []int, nums2 []int) int {
    //      1 2 3
    //   0  0 0 0
    // 2 0  0 1 0
    // 3 0  0 0 2
    // 4 0  0 0 0

    dp := make([][]int, len(nums1) + 1)

    for j := range len(nums1) + 1 {
        dp[j] =  make([]int, len(nums2) + 1)
    }


    max := 0

    for  i := 0; i < len(nums1); i++ {
        for j := 0; j < len(nums2); j++ {
            if nums1[i] == nums2[j] {
                dp[i + 1][j + 1] = dp[i][j] + 1
                if dp[i + 1][j + 1] > max {
                    max = dp[i + 1][j + 1]
                }
            }
        }
    }

    return max

}