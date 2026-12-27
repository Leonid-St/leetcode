// Last updated: 27.12.2026, 23:08:21
func countNegatives(grid [][]int) int {
    sum := 0
    for i := range grid {
        l , r := 0,  len(grid[i]) - 1
        for l <= r  {
            mid := (r + l ) / 2
            if grid[i][mid] < 0 {
                r = mid - 1
            } else {
                l = mid +1
            }
        }
        sum += len(grid[i]) - l
    }
    return sum 
}