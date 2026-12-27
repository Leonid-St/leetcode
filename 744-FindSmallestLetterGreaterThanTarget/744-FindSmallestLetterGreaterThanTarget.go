// Last updated: 27.12.2026, 23:10:09
func nextGreatestLetter(letters []byte, target byte) byte {
    // bi-search to find letter
    left, right, mid := 0, len(letters) - 1 , 0
    for left <= right {
        mid = left + (right - left ) / 2
        if letters[mid] == target {
            break
        } else if letters[mid] < target {
            left = mid + 1
        } else {
            right = mid - 1
        }
    }

    for left < len(letters) && letters[left] <= target {
        left++
    }   

    if left == len(letters) {
        return letters[0]
    }

    return letters[left]
}