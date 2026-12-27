// Last updated: 27.12.2026, 23:11:14
func islandPerimeter(grid [][]int) int {
    output := 0
    for row := range grid {
        for col, isLand := range grid[row] {
            if isLand == 1 {
                //up
                if row == 0 {
                    output++
                } else if grid[row - 1][col]  == 0{
                    output++
                }
                // left 
                if col == 0 {
                    output++
                } else if grid[row][col - 1] == 0 {
                    output++
                }
                // right 
                if col == len(grid[row]) - 1 {
                    output++
                } else if grid[row][col + 1] == 0 {
                    output++
                }

                //bottom
                if row == len(grid) - 1 {
                    output++
                } else if grid[row + 1][col] == 0 {
                    output++
                }

            }
        }
    }

    return output
}