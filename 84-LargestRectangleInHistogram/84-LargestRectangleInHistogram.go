// Last updated: 27.12.2026, 23:14:38
func largestRectangleArea(heights []int) int {
    // идея в том чтобы испольщовать монотонно  возрастающий стек.
    // процессинга стека заключаается в том что мы берем текущий heights[i]
    // и сравинваем с текущим верхним на сткеке
    // пока на верху стека heights[ stack[len(stack)-1] ]  лежит высота больше чем текущий heights[i]
    // то значит мы для heights[ stack[len(stack)-1] ]  нашли пару которая ниже и нужно считать квадрат
    // ( i - 1 - stack[len(stack)-1] ) *  heights[ stack[len(stack)-1] ] 
    // если квадрат получился больше max  то max = квадрат
    // процессим пока heights[i] меньше верхушки стека ( то есть пока heights[i]  то пара для верхушки стека)
    //  после кладем heights[i] на верхушку стка и ищем для нее меньшую пару
    highest := 0
    stack := []int{}
    heights = append(heights, 0)
    lenHeights := len(heights)
    for i := 0; i < lenHeights; i++ {
        for len(stack) > 0 && heights [ stack[len(stack) - 1] ] >= heights[i] {
            right := stack[len(stack) - 1] // правая граница
            // сразу убираем верхушку из стека и теперь там лежит левая граница
            stack = stack[:len(stack) - 1]
            left :=  -1
            if len(stack) > 0 {
                left = stack[ len(stack) -1 ]
            }
            localHighest := (i - 1 - left ) * heights[ right] 
            if localHighest > highest {
                highest = localHighest
            }
            
        }

        stack = append(stack, i)
    }

    return highest

}