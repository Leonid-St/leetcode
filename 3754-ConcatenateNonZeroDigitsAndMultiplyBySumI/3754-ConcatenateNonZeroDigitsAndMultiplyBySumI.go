// Last updated: 27.12.2026, 23:04:59
func sumAndMultiply(n int) int64 {
    var x, sum,d int64 = 0, 0, 0
    s := strconv.Itoa(n)
    for _, c := range s {
        d = int64(c - '0')
        if d != 0 {
            sum += d
            x = x * 10 + d
        }
    }

    return sum * x
}