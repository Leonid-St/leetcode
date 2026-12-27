// Last updated: 27.12.2026, 23:07:54
func shuffle(nums []int, n int) []int {
	ans := make([]int, 2*n)
	for i := 0; i < n; i++ {
		ans[2*i] = nums[i]
		ans[2*i+1] = nums[i+n]
	}
	return ans
}

