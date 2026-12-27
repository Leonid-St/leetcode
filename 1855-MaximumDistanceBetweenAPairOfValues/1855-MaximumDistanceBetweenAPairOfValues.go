// Last updated: 27.12.2026, 23:07:09
func maxDistance(nums1 []int, nums2 []int) int {
    //nums1 = [55,30,5,4,2],
    // nums2 = [100,20,10,10,5] . 
    //  (0,0), (2,2), (2,3), (2,4), (3,3), (3,4), and (4,4)
    // maxDis:=0
    // j:= 0
    // for i:=0; i <= len(nums1); i++  {
    //  if j < i { j = i }
    // for  j < len(nums2) && nums1[i] <= nums2[j] { j++ }  

    // 
    // dis = j-1 - i 
    // if dis > maxDis { maxDis = dis }

    maxDis , j := 0, 0
    for i :=0; i<len(nums1); i++ {
        if j < i {
             j = i
        }
        
        for j < len(nums2) && nums1[i] <= nums2[j] {
            j++
        }

        dis := j-1 -i
        if dis> maxDis{
            maxDis = dis
        }

    }

    return maxDis
    
}