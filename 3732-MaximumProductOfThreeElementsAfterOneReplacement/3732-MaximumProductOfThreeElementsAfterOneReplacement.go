// Last updated: 27.12.2026, 23:05:03
func maxProduct(nums []int) int64 {
    var product int64 = 1 
    mod := func(n int64) int64 {
        if n < 0 {
            return -n
        }

        return n
    }

    max1 := mod(int64(nums[0]))
    iMax1 := 0
    max2 := mod(int64(nums[1]))
    for i, n := range nums {
        var N int64= int64(n)
        modN := mod(N)
        if modN > max1 {
            max2 = max1

            max1 = modN
            iMax1 = i
        }

        if modN <= max1 && modN >= max2 && i != iMax1 {
            max2 = modN
        }
    }

    product = max2 * max1 * 10_0000

    if product < 0 {
        return mod(product)
    }

    return product
}