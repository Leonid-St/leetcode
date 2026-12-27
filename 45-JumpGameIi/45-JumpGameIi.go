// Last updated: 27.12.2026, 23:15:39
func jump(nums []int) int {
    if len(nums) == 1 {
        return 0
    }
    
    jumps := 0

    currentJump := 0

    maxReachable := 0

    for i, n := range nums {
        maxReachable = max(maxReachable, i + n )

        if i == currentJump {
            jumps++
            currentJump = maxReachable
        }

        if currentJump >= len(nums) - 1 {
            return jumps
        }
    }

    return jumps
}