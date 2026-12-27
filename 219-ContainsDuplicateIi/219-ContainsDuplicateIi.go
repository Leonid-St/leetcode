// Last updated: 27.12.2026, 23:13:14
func containsNearbyDuplicate(nums []int, k int) bool {
    if k > len(nums){
        k = len(nums)
    }
    left := 0 
    right := 0

    mapa := make(map[int]struct{})

    for right < k {
        if _, ok := mapa[nums[right]]; ok {
            return true
        }
        
        mapa[nums[right]] = struct{}{}

        right++
    }

    for right < len(nums) {
        if _, ok := mapa[nums[right]]; ok {
            return true
        }

        mapa[nums[right]] = struct{}{}

        delete(mapa, nums[left])
        left++
        right++
    }

    return false
}