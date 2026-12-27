// Last updated: 27.12.2026, 23:10:31
func calPoints(operations []string) int {
    stack := []int{}
    var one, two int 
    for _, op := range operations {
        if op == "+" {
            one = stack[len(stack) - 1]
            //stack = stack[:len(stack) -1]
            two = stack[len(stack) - 2]
            //stack = stack[:len(stack) -1]
            stack = append(stack, one+ two)
        } else if op == "D" {
            one = stack[len(stack) - 1]
            //stack = stack[:len(stack) -1]
            stack = append(stack, 2 * one)
        } else if op == "C" {
            stack = stack[:len(stack) -1]
        } else {
            n,_ := strconv.Atoi(op)
            stack = append(stack, n)
        }
    }

    answer := 0
    for _, n := range stack {
        answer+= n
    }

    return answer 
}