// Last updated: 27.12.2026, 23:07:38
func diagonalSum(mat [][]int) int {
    n := len(mat) - 1 
    sum := 0
    for i, row := range mat {
        for j, d := range row {
            if j==i {
                sum +=d
            } else if i + j == n  {
                sum +=d
            }

        }
    }

    return sum
}