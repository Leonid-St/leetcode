// Last updated: 27.12.2026, 23:09:17
func fib(n int) int {
    first, second, next := 0, 1, 0

    if n == 0 {
        return first
    }

    if n == 1 {
        return second
    }

    for i:= 1; i < n; i++  {
        next = first + second
        first , second = second, next 
    }

    return next
}