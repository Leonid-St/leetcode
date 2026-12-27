// Last updated: 27.12.2026, 23:07:41
func countOdds(low int, high int) int {
    if low  % 2 == 0 {
        low++
    }
    if low > high {
        return 0
    }
    return ((high-low) / 2 ) + 1 
}