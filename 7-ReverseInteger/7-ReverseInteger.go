// Last updated: 27.12.2026, 23:16:34
func reverse(x int) int {
    // 1 2 3 % 10 = 3
    // 1 2 3 % 100 = 23
    //
    // 1 2 3 / 10  = 12
    // 1 2 % 10 = 2
    // 1 2 / 10 = 2
    // 1 % 10 = 1

    if int(int32(x)) != x {
        return 0
    }

    nums := []int{} 
    var n int
    copyX := abc(x)
    for copyX >= 10 {
        n = copyX % 10
        nums  = append(nums, n)
        copyX /= 10
    }

    nums  = append(nums, copyX)

    reverse := 0

    for i := 0; i < len(nums); i++ {
        reverse = reverse + nums[i]
        if i != len(nums) - 1  {
            reverse *=10
        }
    }

    if int(int32(reverse)) != reverse {
        return 0
    }
    
    if x > 0 {
        return reverse
    } 

    return -reverse
}

func abc(x int) int{
    if x < 0 {
        return -x
    } 

    return x
}