// Last updated: 27.12.2026, 23:13:54
func evalRPN(tokens []string) int {
    stack := []int{}

    pop := func() int {
        last := len(stack) - 1
        tmp := stack[last]
        stack  = stack[:last]
        return tmp
    }

    push := func(value int ) {
        stack  = append(stack, value)
    }

    isOperation :=  func(token string) bool {
        if token == "+" || token == "-" || token == "*" || token == "/"{
            return true
        } 
        
        return false 
    }

    makeOperation := func(operation string, first, second int) int {
        if operation == "+" {

            return first + second
        } else if  operation == "-" {

            return first - second
        } else if  operation == "*" {

            return first * second
        } else {

            return first / second
        }
    }

    for _,token :=range tokens{
        if isOperation(token) {
           first := pop()
           second := pop()
           third := makeOperation(token, second, first)
           push(third)
        } else {
            intToken,_ := strconv.Atoi(token)
            push(intToken)
        }
    }

    return pop()
}