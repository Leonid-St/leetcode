// Last updated: 27.12.2026, 23:15:24
func spiralOrder(matrix [][]int) []int {
    direction := 1
    m, n := len(matrix), len(matrix[0])
    answer := make([]int,m*n)
    p := 0
    i := 0
    j := -1

    for n*m > 0 {
        for range n {
            j += direction
            answer[p] = matrix[i][j]
            p++
        }
        m--
        for range m {
            i += direction
            answer[p] = matrix[i][j]
            p++
        }
        n--
        direction *=-1
    }

    return answer
}