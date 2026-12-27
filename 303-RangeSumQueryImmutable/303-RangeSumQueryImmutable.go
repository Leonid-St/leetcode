// Last updated: 27.12.2026, 23:12:40
type NumArray struct {
    prefixes []int
}


func Constructor(nums []int) NumArray {
    prefixes := make([]int, len(nums) + 1)
    sum:=0
    prefixes[sum] = 0
    for i := 1; i < len(prefixes); i++ {
        sum += nums[i-1]
        prefixes[i] = sum
    }

    return NumArray{
        prefixes:prefixes,
    }
}

// -2, 0, 3, -5, 2, -1
//  0 -2 -2  1  -4  -2  -3  
// 0 2 -> 1 
func (this *NumArray) SumRange(left int, right int) int {
    return this.prefixes[right+1] - this.prefixes[left]
}


/**
 * Your NumArray object will be instantiated and called as such:
 * obj := Constructor(nums);
 * param_1 := obj.SumRange(left,right);
 */