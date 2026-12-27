// Last updated: 27.12.2026, 23:07:58
func maxProduct(nums []int) int {
    one, two := 0,0 
    for _,n := range nums {
        if n >= one && n >= two {
            two = one
            one = n
        } else if n >= two {
            two = n
        }
    }   
    return (one - 1) * ( two -1 )  
}