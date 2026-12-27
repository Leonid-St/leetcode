// Last updated: 27.12.2026, 23:05:11
func longestSubarray(nums []int) int {
    L := len(nums)
    longest, prev := 1, 0
    left := 0
    for left < L {
        right := left
        for right + 1 < L && nums[right] <= nums[right + 1] {
            right++
        }
        localLongest := right - left + 1
        if localLongest > longest {
            longest = localLongest
        }
        localLongestWithOne := localLongest + 1
        if localLongestWithOne < L {
            if localLongestWithOne > longest {
                longest = localLongestWithOne
            }
        }

        if left > 0 && (prev == 1 || localLongest == 1 || nums[left-2] <= nums[left] || nums[left -1] <= nums[left+1] ) {
            summa := localLongest + prev
            if  summa > longest {
                longest = summa
            }
        }

        prev = localLongest
        left = right + 1

        
    }

    return longest 
}