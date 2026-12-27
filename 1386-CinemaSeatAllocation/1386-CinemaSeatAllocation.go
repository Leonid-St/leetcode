// Last updated: 27.12.2026, 23:08:12
func maxNumberOfFamilies(n int, reservedSeats [][]int) int {

    lookup := map[int][]bool{}

    for _, res := range reservedSeats {
        if _, ok :=lookup[res[0]]; !ok {
            lookup[res[0]] = make([]bool, 11)
        }

        lookup[res[0]][res[1]] = true

    }

    answer := n * 2

    for _, seats := range lookup {
        left := !seats[2] && !seats[3] && !seats[4] && !seats[5]  
        right := !seats[6] && !seats[7] && !seats[8] && !seats[9] 
        mid := !seats[4] && !seats[5] && !seats[6] && !seats[7] 

        if left && right {
            continue
        } else if left || right || mid {
            answer--
        } else {
            answer -= 2
        }
    }

    return answer

}