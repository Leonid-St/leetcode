// Last updated: 27.12.2026, 23:15:14
func generateMatrix(n int) [][]int {
    answer := make([][]int, n)
    for i:= 0; i< n; i++ {
        answer[i] = make([]int, n)
    }
    i := 0
    j := -1
    increment := 1
    vertical := n
    horizontal := n
    direction := 1
    for horizontal * vertical > 0{
        for range horizontal {
            j += direction
            answer[i][j] = increment
            increment++ 
        }
        vertical--
        for range vertical {
            i += direction
            answer[i][j] = increment
            increment++ 
        }
        horizontal--
        direction *= -1
    }

    return answer
}