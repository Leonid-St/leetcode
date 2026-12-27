// Last updated: 27.12.2026, 23:13:26
func countPrimes(n int) int {
    if n <= 2 {
        return 0
    }

    sieve := make([]bool,n)
    //fill
    sieve[0], sieve[1] = false, false
    for i := 2; i < n; i++ {
        sieve[i] = true
    }

    for i := 2; i < int(math.Sqrt(float64(n))) + 1; i++ {
        if sieve[i] {
            for j:= i * i; j < n; j = j + i {
                sieve[j] = false
            }
        }
    }

    sum := 0

    for i := range sieve {
        if sieve[i] {
            sum++
        }
    }

    return sum

}