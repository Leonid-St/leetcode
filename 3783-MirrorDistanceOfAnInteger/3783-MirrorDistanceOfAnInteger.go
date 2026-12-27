// Last updated: 27.12.2026, 23:04:56
import "fmt"
func mirrorDistance(n int) int {

    reverse := 0 
    localN := n 
    for localN != 0 {

        reverse = reverse * 10 + localN % 10

        localN /=10
    }

    res := n - reverse

    if res < 0 {
        return -res
    }

    return res
}