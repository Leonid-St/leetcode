// Last updated: 27.12.2026, 23:07:39
func containsCycle(grid [][]byte) bool {

    m, n := len(grid), len(grid[0])


    visit := make([][]bool, m)
    for i := range visit {
        visit[i] = make([]bool, n)
    }

    directions := [][2]int{
        {0, -1}, {0, 1}, {-1, 0}, {1, 0},
    }


    var dfs func(r, c, pr, pc int) bool
    
    dfs = func(r, c, pr, pc int) bool {
        visit[r][c] = true

        for _, d := range directions {
            nr, nc := r+d[0], c+d[1]

            // 4. ЛОГИКА "РОДИТЕЛЯ".
            // Мы пропускаем итерацию ТОЛЬКО если мы вернулись в ту же самую точку.
            if nr == pr && nc == pc {
                continue
            }

            // 5. ГРАНИЦЫ. Строго меньше (<), а не (<=). Индексы идут от 0 до m-1.
            if nr >= 0 && nr < m && nc >= 0 && nc < n {
                if grid[nr][nc] == grid[r][c] {
                    if visit[nr][nc] {
                        return true // Цикл найден!
                    }
                    // Если нашли цикл в глубине, сразу возвращаем true наверх
                    if dfs(nr, nc, r, c) {
                        return true
                    }
                }
            }
        }
        return false // Тупик, цикла здесь нет
    }

    // 6. ЦИКЛ RANGE.
    // Нельзя писать `range m` (по числу). Нужно `row := 0; row < m; row++`.
    for r := 0; r < m; r++ {
        for c := 0; c < n; c++ {
            if !visit[r][c] {
                // Стартовая точка: родителя нет (-1, -1)
                if dfs(r, c, -1, -1) {
                    return true
                }
            }
        }
    }

    return false
}