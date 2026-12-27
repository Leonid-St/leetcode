// Last updated: 27.12.2026, 23:12:39
type NumMatrix struct {
    prefix [][]int
}


func Constructor(matrix [][]int) NumMatrix {

    rowLen := len(matrix)
    colLen := 0
    if rowLen > 0 {
        colLen = len(matrix[0])
    }

    prefix:=make([][]int, rowLen + 1)
   
    for i := range prefix {
        prefix[i] = make([]int, colLen + 1)
    }

    // 1 2 3
    // 4 5 6 
    // 7 8 9
    // 1 1 , 2 2 -> 5 + 6 + 8 + 9 = 28
    // 0 0 , 2 ,2 -> 45 
    // 1 2 3
    // 0 1 3 6

    // 1 0
    // 4 1
    // 7 5 
    //  12
 
    //  0  0  0  0
    //  0  1  3  6
    //  0  5 12  21
    //  0 12 27  45

    for i:=1; i <= rowLen; i++ {
        for j:=1; j <= colLen; j++ {
            prefix[i][j] = prefix[i-1][j] + prefix[i][j-1] - prefix[i-1][j-1] + matrix[i-1][j-1]
        }
    }

    return NumMatrix {
        prefix: prefix,
    }
}



func (this *NumMatrix) SumRegion(row1 int, col1 int, row2 int, col2 int) int {
    // 
    return this.prefix[row2+1][col2+1] - this.prefix[row2+1][col1] - this.prefix[row1][col2+1] + this.prefix[row1][col1]
}   


/**
 * Your NumMatrix object will be instantiated and called as such:
 * obj := Constructor(matrix);
 * param_1 := obj.SumRegion(row1,col1,row2,col2);
 */