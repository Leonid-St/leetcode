// Last updated: 27.12.2026, 23:08:26
func tictactoe(moves [][]int) string {
    n := 3
    rows, cols, diag, antiDiag := make([]int, n), make([]int, n), 0, 0
    
    player := 1
    for _, m := range moves {
            rows[m[0]] += player
            cols[m[1]] += player
            if m[0] == m[1]{
                diag  += player
            }

            if m[0] + m[1] == n - 1 {
                antiDiag += player
            }
        

        if abc(rows[m[0]]) == n ||
         abc(cols[m[1]]) == n  || abc(diag) == n || abc(antiDiag) == n {
            if player == -1 {
                return "B"
            }
            
            return "A"
        }

        player *= -1
    }


    if len(moves) < n*n {
        return "Pending"
    } 

    return "Draw"
}


func abc(a int) int {
    if a < 0 {
        return  -a
    }

    return a
}

 
