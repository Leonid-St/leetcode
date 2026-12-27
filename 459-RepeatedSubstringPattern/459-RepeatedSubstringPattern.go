// Last updated: 27.12.2026, 23:11:16
func repeatedSubstringPattern(s string) bool {
    n := len(s)
    // if n % 2 != 0 {
    //     return false
    // }

    for i := 1; i <= n / 2; i++ {
        if n % i == 0 {
            var sb strings.Builder

            for j := 0;  j < n / i; j++ {
                sb.WriteString(s[:i])
            }

            if s == sb.String(){
                return true
            }
        }
    } 
 
    return false
}