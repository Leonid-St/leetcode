// Last updated: 27.12.2026, 23:06:24
import "math"

func mostFrequentEven(nums []int) int {
    result := -1

    count := map[int]int{}

    for _, n := range nums {
        if n % 2 == 0 {
            count[n]++
        }
    }

    if len(count) == 0 {
        return result
    }

    smallestN := math.MaxInt64

    maxC := 0

    for n, c := range count {
        if c > maxC {
            smallestN = n
            maxC = c
        } else if c == maxC {
            if n < smallestN {
                smallestN = n
            }
        }
    }

    return smallestN
}