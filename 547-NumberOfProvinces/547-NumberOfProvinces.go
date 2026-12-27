// Last updated: 27.12.2026, 23:11:05
func findCircleNum(isConnected [][]int) int {

    //  используем обход в глубину + сохраняем уже посещенные ноды
    // ответом будет то сколько раз мы запускали обход и заходили при этом
    // в непосещенную ноду
    visited := make([]bool, len(isConnected) )
    answer := 0

    var dfs func(i int)
    dfs = func(i int) {
        if visited[i] {
            return
        }
        visited[i] = true
        
        for j := 0; j < len(isConnected); j++ {
            if isConnected[i][j] == 1 {
                dfs(j)
            }
        } 
    }

    for i := 0; i < len(isConnected); i++ {
        if visited[i] {
            continue
        }
        answer++
        dfs(i)
    }

    return answer

}