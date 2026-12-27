// Last updated: 27.12.2026, 23:10:45
func predictPartyVictory(senate string) string {
    //"DDRRR"
    //"Radiant"
    R := []int{}
    D := []int{}
    
    for i, r := range senate {
        if r == 'D' {
            D = append(D, i)
        } else {
            R = append(R, i)
        }
    }
    indexR, indexD := 0, 0
    for len(R) > 0 && len(D) > 0 {
        indexR = R[0]
        indexD = D[0]

        R = R[1:]
        D = D[1:]

        if indexR > indexD {
            D = append(D, indexD + len(senate))
        } else {
            R = append(R, indexR + len(senate))
        }
    }

    if len(D) > 0 {
        return "Dire"
    }

    return "Radiant"
}