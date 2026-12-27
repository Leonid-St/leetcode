// Last updated: 27.12.2026, 23:07:52
func average(salary []int) float64 {
    max := 0
    min := math.MaxInt
    sum := 0
    for _, s := range salary {
        sum +=s

        if s > max {
            max = s
        }

        if s < min {
            min = s
        }
    }

    sum -= min
    sum -= max 

    return float64(sum) / float64(len(salary) - 2 )
}