// Last updated: 27.12.2026, 23:07:00
func findFarmland(land [][]int) [][]int {
    rows := len(land)
    columns := len(land[0])
    answer := [][]int{}
    for y := 0; y < rows; y++ {
        for x := 0; x < columns; x++ {
            if land[y][x] == 0 {
                continue
            }

            y2, x2 := y, x
            for y2 + 1 < rows && land[y2 + 1][x] == 1 {
                y2++
            }
            for x2 + 1 < columns  && land[y][x2 + 1] == 1 {
                x2++
            } 

            for i := y; i <= y2; i++ {
                for j := x; j <= x2; j++ {
                    land[i][j] = 0
                } 
            }
            answer = append(
                answer,
                []int{y, x, y2, x2},
            )
            
        }
    }

    return answer
    // seen := make([][]bool, rows)

    // for i := range seen {
    //     seen[i] = make([]bool, columns)
    // }

    // var dfs func(y,x int) (int,int)
    // dfs = func(y,x int) (int,int) {
        
    //     seen[y][x] = true

    //     maxY, maxX := y, x
    //     if y + 1 <= rows - 1 && !seen[y + 1][x] && land[y + 1][x] != 0 {
    //         lY,lX := dfs(y + 1, x)
    //         if lY > maxY {
    //             maxY = lY
    //         }
    //         if lX > maxX{
    //             maxX = lX
    //         }
    //     }

    //     if x + 1 <= columns - 1 && !seen[y][x + 1] && land[y][x + 1] != 0 {
    //         lY,lX := dfs(y, x + 1)
    //         if lY > maxY {
    //             maxY = lY
    //         }
    //         if lX > maxX{
    //             maxX = lX
    //         }
    //     }
        
    //     return  maxY, maxX

    // }

    // answer := make([][]int, 0)

    // for y := 0; y < rows; y++ {
    //     for x := 0; x < columns; x++{
    //         if seen[y][x] {
    //             continue
    //         }

    //         seen[y][x] = true

    //         if land[y][x] == 0 {
    //             continue
    //         }

    //         leftUpperCornY := y
    //         leftUpperCornX := x

    //         rightDownCornY, rightDownCornX := dfs(y,x)

    //         answer = append(
    //             answer,
    //             []int{leftUpperCornY, leftUpperCornX, rightDownCornY, rightDownCornX},
    //         )
    //     }
    // }

    // return answer
}