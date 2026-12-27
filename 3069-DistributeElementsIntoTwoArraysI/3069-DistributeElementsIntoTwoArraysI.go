// Last updated: 27.12.2026, 23:05:59
func resultArray(nums []int) []int {
    arr1 := []int{nums[0]}
    arr2 := []int{nums[1]}

    p := 2
    for p < len(nums) {
        n1 := arr1[len(arr1) - 1]
        n2 := arr2[len(arr2) - 1]
        if n1 > n2 {
            arr1 = append(arr1, nums[p])
        } else {
            arr2 = append(arr2, nums[p])
        }
        p++
    }
    return append(arr1, arr2...)
}