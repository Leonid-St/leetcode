// Last updated: 27.12.2026, 23:16:17
func threeSumClosest(nums []int, target int) int {
    slices.Sort(nums) 

    closet := nums[0] + nums[1] + nums[2] 

    for i:=0; i < len(nums) - 2; i++ {
        left, right := i + 1, len(nums) - 1
        for left < right {
            sum := nums[left] + nums[i] + nums[right]
            if sum == target {
                return sum
            }

            if abc(sum - target) < abc(closet - target) {
                closet = sum
            }

            if sum > target {
                right--
            } else {
                left++
            }
        }
    }

    return closet
}

func abc(x int) int {
    if x < 0 {
        return - x
    }

    return x
}