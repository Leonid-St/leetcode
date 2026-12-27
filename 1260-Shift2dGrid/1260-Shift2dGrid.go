// Last updated: 27.12.2026, 23:08:35
func shiftGrid(grid [][]int, k int) [][]int {
    m, n := len(grid) , len(grid[0])
    // k = 4
    // 1 2 3 4 5 6 7 8 9
    // 1) -> 9 8 7 6 5 4 3 2 1
    // 2) -> 6 7 8 9 | 5 4 3 2 1 
    // 3) -> 6 7 8 9 | 1 2 3 4 5 // done 

    total := m * n

    k = k % total

    if k == 0 {
        return grid
    }
    row1, col1, row2,col2 := 0,0,0,0
    
    reverse := func(start, end int )  {
        for start < end {
            row1, col1 =  start / n, start % n
            row2,col2 = end / n , end % n

            grid[row1][col1], grid[row2][col2] = grid[row2][col2], grid[row1][col1]

            start++
            end--
        }
        
    }


    reverse(0, total -1)

    reverse(0, k - 1)

    reverse(k, total -1)


    return grid
}