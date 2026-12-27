// Last updated: 27.12.2026, 23:09:39
func peakIndexInMountainArray(arr []int) int {
    //[3,4,5,1]

    left, right := 0, len(arr) - 1
    var mid int
    for left < right {
        mid = left + ( right - left ) / 2
        if arr[mid] < arr[mid + 1] {
            left = mid + 1
        } else {
            right = mid
        }
    }

    return left
}