// Last updated: 27.12.2026, 23:14:53
func setZeroes(matrix [][]int)  {

    firstColIsZoro := false

    for i := range matrix {
        if matrix[i][0]  == 0 {
            firstColIsZoro = true
        }
        for j := 1; j < len(matrix[i]); j++ {
            if matrix[i][j] == 0 {
                matrix[i][0] = 0
                matrix[0][j] = 0
            }
        }
    }

    for i := 1; i < len(matrix); i++ {
        for j := 1; j <  len(matrix[i]); j++ {
            if matrix[i][0] == 0 || matrix[0][j] == 0 {
                matrix[i][j] =0
            }
        }
    }

    if matrix[0][0] == 0 {
        for j:= range matrix[0]{
            matrix[0][j] = 0
        }
    }
    
    if firstColIsZoro {
        for i := range len(matrix) {
            matrix[i][0] = 0
        }
    }
}