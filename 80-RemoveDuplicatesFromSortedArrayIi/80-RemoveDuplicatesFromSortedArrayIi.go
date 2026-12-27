// Last updated: 27.12.2026, 23:14:48
func removeDuplicates(nums []int) int {
    res:= 0
    count:=1
    for i:=1; i < len(nums); i++ {
        // 0,0,0,1,1,1,1,2,3,3
        //Output: 7, nums = [0,0,1,1,2,3,3,_,_]
        if nums[i] == nums[res] && count <= 1 {
            count++
            res++
        }else if nums[i] != nums[res] {
            res++
            count = 1
        }
        
        nums[res]=nums[i];
    } 

    return res+1
}