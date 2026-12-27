// Last updated: 27.12.2026, 23:16:16
import (
	"slices"
	"cmp"
)

func fourSum(nums []int, target int) [][]int {
	res := make([][]int, 0)

    resSet:=make(map[[4]int]struct{})

    ma:= make(map[int][][2]int)



	lenNums := len(nums)

	slices.SortFunc(nums, func(i, j int) int {
		return cmp.Compare(i, j)
	})

	for i3 := 1; i3 < lenNums -1; i3++ {

		for i4 := i3 + 1; i4 < lenNums  ; i4++ {
            compl:= target - (nums[i3] + nums[i4])
            if  pairs,ok:= ma[ compl ]; ok {
                for _, pair := range pairs {
                   resSet[ [4]int{nums[ pair[0] ] , nums[ pair[1] ], nums[i3], nums[i4] } ] = struct{}{} 
                }
            }
			
		}

        for i:=0; i < i3; i++ {
            s:= nums[i] + nums[i3]
            ma[s] = append(ma[s],[2]int{i , i3} )
        }

	}

    for r := range resSet {
        res = append(res,r[:])
    }

	return res
}