// Last updated: 27.12.2026, 23:06:16
func twoEditWords(queries []string, dictionary []string) []string {
    res:=make([]string,0)

    for _,q:= range queries {
        for _,d:= range dictionary {
            diff:=0
            for chI,c := range d {
                if rune(q[chI]) != c {
                    diff++
                }
            }
            if diff <= 2 {
                res = append(res,q)
                break
            }
        }
    }

    return res
}