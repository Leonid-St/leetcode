// Last updated: 27.12.2026, 23:14:12
func generate(numRows int) [][]int {
    result := [][]int{}
    if numRows == 0 {
        return result
    }

    result = append(result,[]int{1})



    for i:=1; i < numRows; i++ {
    
        prev_layer := result[i -1]
        layer := []int{1}

        for j:=1 ; j<i; j++ {
            layer = append(layer,prev_layer[j] + prev_layer[j - 1] )
        }

        layer = append(layer,1)    
        result = append(result, layer)
    }

    return result

}