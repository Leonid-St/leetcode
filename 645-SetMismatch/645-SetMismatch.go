// Last updated: 27.12.2026, 23:10:46
func findErrorNums(nums []int) []int {
	n := len(nums)
	count := make([]int, n+1) // счетчик для чисел 1..n

	// Подсчитываем частоту каждого числа
	for _, num := range nums {
		count[num]++
	}

	duplicate, missing := 0, 0
	for i := 1; i <= n; i++ {
		if count[i] == 2 {
			duplicate = i
		} else if count[i] == 0 {
			missing = i
		}
	}

	return []int{duplicate, missing}
}

