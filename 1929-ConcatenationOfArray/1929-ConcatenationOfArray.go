// Last updated: 27.12.2026, 23:07:08
func getConcatenation(nums []int) []int {
	return append(append(make([]int, 0, len(nums)*2), nums...), nums...)
}