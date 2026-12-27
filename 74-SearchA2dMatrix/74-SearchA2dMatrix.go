// Last updated: 27.12.2026, 23:14:50
func searchMatrix(matrix [][]int, target int) bool {
    rows := len(matrix)

    columns := len(matrix[0])

    l, r := 0, rows * columns - 1
    for l <= r {
        mid := l + ( (r - l) / 2 )
        x := matrix[mid / columns][mid % columns]
        if x == target {
            return true
        } else if x < target {
            l = mid + 1
        }else {
            r = mid -1
        }
    }
    
    return false
    // lRow, rRow := 0, len(matrix) - 1
    // lastInRow := len(matrix[0]) - 1
    // mid :=  lRow + ( (rRow - lRow) / 2)
    // for lRow <= rRow {
    //     mid = lRow + ( (rRow - lRow) / 2)
    //     if matrix[mid][lastInRow] == target {
    //         return true
    //     } else if matrix[mid][0] == target {
    //         return true
    //     } else if matrix[mid][lastInRow] > target && matrix[mid][0] < target {
    //         break 
    //     } else if matrix[mid][0] > target && matrix[mid][lastInRow] > target {
    //         rRow = mid - 1
    //     } else if matrix[mid][lastInRow] < target && matrix[mid][0] < target  {
    //         lRow = mid + 1
    //     }
    // }

    // l, r := 0, len(matrix[mid]) - 1
    // row :=  matrix[mid]
    // for l <= r {
    //     mid = l + ( (r - l ) / 2)
    //     if row[mid] == target {
    //         return true
    //     } else if row[mid] < target {
    //         l = mid + 1
    //     } else {
    //         r = mid - 1
    //     }
    // }

    // return false
}