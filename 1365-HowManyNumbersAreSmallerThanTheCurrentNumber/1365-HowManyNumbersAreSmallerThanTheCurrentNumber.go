// Last updated: 27.12.2026, 23:08:19
func smallerNumbersThanCurrent(nums []int) []int {
	n := len(nums)
	result := make([]int, n)

	index := make([]int, 101)

	for i := 0; i < n; i++ {
		index[nums[i]]++
	}

	for i := 1; i <= 100; i++ {
		index[i] += index[i-1]
	}

	for i := 0; i < n; i++ {
		if nums[i] == 0 {
			result[i] = 0
		} else {
			result[i] = index[nums[i]-1]
		}
	}

    return result
}