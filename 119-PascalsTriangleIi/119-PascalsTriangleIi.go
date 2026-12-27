// Last updated: 27.12.2026, 23:14:09
func getRow(rowIndex int) []int {
    result := []int{1}
    if rowIndex == 0 {
        return result
    }

    for i:=1; i <= rowIndex; i++ {
        prev_layer := result 

        current_layer := []int{1}

        for j:=1; j <i; j++ {
            current_layer = append(current_layer, prev_layer[j] +prev_layer[j - 1] )
        }

        current_layer = append(current_layer,1)

        result = current_layer
    }

    return result
}