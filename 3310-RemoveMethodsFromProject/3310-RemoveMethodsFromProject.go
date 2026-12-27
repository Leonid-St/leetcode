// Last updated: 27.12.2026, 23:05:55
func remainingMethods(n int, k int, invocations [][]int) []int {

    adjacency := make([][]int, n)
    // строим матрицу смежности 
    for _, inv := range invocations {
        adjacency[inv [ 0 ] ] = append(adjacency[inv [ 0 ] ], inv[1])
    }

    //строим блек лист
    blackList := make([]bool, n)
    blackList[k] = true
    stack := []int{k}
    for len(stack) > 0 {
        curr := stack[0]
        stack = stack[1:]
        for _, goTo := range adjacency[curr] {
            if !blackList[goTo]{
                blackList[goTo] = true
                stack =  append(stack, goTo )
            }
        }
    }

    // пытаемся понять есть ли методы не из черного списка  которые вызываеют методы из черного списка 
    for _, a := range invocations {
        if !blackList[a[0]] && blackList[a[1]] {
            answer := make([]int, n)
            for i:= range n {
                answer[i] = i
            }
            return answer
        }
    }

    answer := []int{}

    for i, m := range blackList {
        if !m {
            answer = append(answer, i)
        }
    }

    return answer

}