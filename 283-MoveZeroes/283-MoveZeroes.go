// Last updated: 27.12.2026, 23:12:50
func moveZeroes(nums []int)  {
    // numOf0 := 0
    // // 0,1,0,3,12
    // // 
    // for i:=0; i < len(nums); i++ {
    //     if nums[i] == 0 {
    //         numOf0++
    //     } else  if numOf0 != 0 {
    //         nums[i], nums[i - numOf0] = 0, nums[i]
    //     }
    // }

    // write := 0
    // for i := 0; i < len(nums); i++ {
    //     if nums[i] != 0 {
    //         nums[write] = nums[i]
    //         write++ 
    //     }
    // }

    // for i := write; i < len(nums); i++{
    //     nums[i] = 0
    // }



    ///











    write := 0

    for read := 0; read < len(nums); read++ {
        if nums[read] != 0 {
            nums[write] = nums[read]
            write++
        }
    }

    for i := write; i < len(nums); i++ {
        nums[i] = 0
    }
}