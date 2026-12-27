// Last updated: 27.12.2026, 23:04:44
func gcdSum(nums []int) int64 {
    prefixGCD := make([]int, len(nums))
    max := math.MinInt

    gcd := func(a,b int) int {
        for b != 0{
            a, b = b, a % b
        }

        return a
    }
    for i, n := range nums {
        if n > max{
            max = n
        }

        prefixGCD[i] = gcd(max, n)
    }

    slices.Sort(prefixGCD)

    l, r := 0, len(prefixGCD) - 1

    sum := 0
    for l < r {
        sum += gcd(prefixGCD[l], prefixGCD[r])
        l++
        r--
    }

    return int64(sum)
}