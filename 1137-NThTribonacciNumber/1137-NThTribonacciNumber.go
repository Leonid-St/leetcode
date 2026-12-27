// Last updated: 27.12.2026, 23:08:41
func tribonacci(n int) int {
    t0 := 0
    if n == 0 {
        return t0
    } 

    t1 := 1
    if n == 1 {
        return t1
    }

    t2 := 1

    if n == 2 {
        return t2
    }

    next := 0
    for i := 2; i < n; i++ {
        
        next = t0 + t1 + t2 
        t0 = t1
        t1 = t2
        t2 = next
    }

    return next
}