// Last updated: 27.12.2026, 23:07:44
func canMakeArithmeticProgression(arr []int) bool {
    var quick func(a []int)
    quick = func(a []int) {
        if len(a) < 2 {
            return
        }
        pivot := a[len(a) / 2]

        left , right := 0, len(a) -1
        for left <= right {
            for a[left] < pivot {
                left++
            }

            for a[right] > pivot {
                right--
            }

            if left <= right {
                a[left], a[right] = a[right], a[left]
                left++
                right--
            }
        }

        if right > 0 {
            quick(a[:right + 1])
        }
        if left < len(arr) {
            quick(a[left:])
        }

    }

    quick(arr)
    prev := arr[1] - arr[0]
    for i := 2; i < len(arr); i++ {
        if arr[i] - arr[i - 1] != prev {
            return false
        }
    }

    return true
}