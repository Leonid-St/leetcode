// Last updated: 27.12.2026, 23:10:52
func maximumProduct(nums []int) int {
    MaxOne, MaxTwo, MaxThree := math.MinInt, math.MinInt, math.MinInt
    MinOne, MinTwo := math.MaxInt, math.MaxInt
    for _, n := range nums  {
        if n <= MinOne {
            MinTwo = MinOne
            MinOne = n
        } else if n <= MinTwo {
            MinTwo = n   
        }
        
        if n >= MaxOne && n >= MaxTwo && n >= MaxThree {
            MaxThree = MaxTwo
            MaxTwo = MaxOne
            MaxOne = n
        } else if n >= MaxTwo && n >= MaxThree {
            MaxThree = MaxTwo
            MaxTwo = n
        } else if n >= MaxThree {
            MaxThree = n
        }
    }
    if MaxOne * MaxTwo * MaxThree > MinOne * MinTwo * MaxOne {
        return  MaxOne * MaxTwo * MaxThree
    }

    return MinOne * MinTwo * MaxOne
}