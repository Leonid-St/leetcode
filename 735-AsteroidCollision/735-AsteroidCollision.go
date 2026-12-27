// Last updated: 27.12.2026, 23:10:17
func asteroidCollision(asteroids []int) []int {

    stack := make([]int, 0, len(asteroids) )

    for _, a := range asteroids {
        alive := true
        for alive && len(stack) > 0 && stack[len(stack) - 1] > 0 && a < 0 {
            if stack[len(stack) - 1] < -a {
                stack = stack[:len(stack) - 1]
                continue
            } 

            if stack[len(stack) - 1] == -a {
                stack = stack[:len(stack) - 1] 
                alive = false
            } else if stack[len(stack) - 1] > -a{
                alive = false
            }

        }
        if alive {
            stack = append(stack, a)
        } 
    }



    return stack
}