// Last updated: 27.12.2026, 23:15:22
func canJump(nums []int) bool {
    lostJump := 0
    // 3 2 1 0 4 
    for _,n := range nums {
        if lostJump  < 0 {
            return false
        }

        if n > lostJump {
            lostJump = n
        }

        lostJump--
    }

    return true
}