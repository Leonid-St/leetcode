// Last updated: 27.12.2026, 23:09:49
func canVisitAllRooms(rooms [][]int) bool {

    start := rooms[0]
    visited := make([]bool, len(rooms))
    var dfs func (r []int)
    dfs = func(r []int)  {
        for _, k := range r {
            if !visited[k] {
                visited[k] = true
                dfs(rooms[k])
            }
        }
    }

    dfs(start)

    for i := 1; i < len(visited); i++ {
        if !visited[i] {
            return false
        }
    }

    return true
}