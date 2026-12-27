// Last updated: 27.12.2026, 23:08:50
func sequentialDigits(low int, high int) []int {
    // 100
    // 300
    // 123, 234, 
    template := "123456789"

    lenLow, lenHigh := len(strconv.Itoa(low)), len(strconv.Itoa(high))

    answer := []int{}

    for length := lenLow; length < lenHigh + 1; length++ {
        for window := 0 ; window < 10 - length; window++ {
            seq, _ := strconv.Atoi( template[ window : window + length ] ) 
            if seq >= low && seq <= high{
                answer = append(answer , seq )
            }
        }
    }

    return answer

}