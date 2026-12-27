// Last updated: 27.12.2026, 23:04:43
func longestArithmetic(nums []int) int {
    L := len(nums)
    if L <= 2 {
        return L
    }
    dpLeft := make([]int, L)
    dpLeft[0] = 1
    dpLeft[1] = 2
    dpRight := make([]int, L)
    dpRight[L - 1] = 1
    dpRight[L - 2] = 2
    longest := 2
    for i := 2; i < L; i++ {
        if nums[i] - nums[i - 1] == nums[i - 1] - nums[i - 2]{
            dpLeft[i] = dpLeft[i - 1] + 1
        } else {
            dpLeft[i] = 2
        }
        if longest < dpLeft[i] {
            longest = dpLeft[i]
        }
       

    }

    for i := L - 3; i >= 0; i-- {
        if nums[i + 1] - nums[i] == nums[i + 2] - nums[i + 1]{
            dpRight[i] = dpRight[i + 1] + 1
        } else {
            dpRight[i] = 2
        }

        if longest < dpRight[i] {
            longest = dpRight[i]
        }
    }
    
    longest = longest + 1
    if longest > L {
        longest = L
    }

    for i := 1; i < L - 1; i++{
        doubleStep := nums[i + 1] - nums[i - 1]
        if doubleStep % 2 !=0 {
            continue
        }
        step := doubleStep / 2
        leftLen := 1
        if i-1 == 0 || nums[i - 1] - nums[i - 2] == step {
            leftLen = dpLeft[i - 1]
        }
        rightLen := 1 
        if i + 1 == L - 1 || nums[i + 2] - nums[i + 1] == step {
            rightLen = dpRight[i + 1]
        }

        if leftLen + 1 + rightLen > longest {
            longest = leftLen + 1 + rightLen
        }  
    
    }


    return longest
}