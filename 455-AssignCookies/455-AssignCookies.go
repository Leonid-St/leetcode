// Last updated: 27.12.2026, 23:11:20
func findContentChildren(g []int, s []int) int {
    slices.Sort(g)  
    slices.Sort(s)

    i,j := 0,0
    output := 0

    for i < len(g)  && j < len(s) {
        child := g[i]
        coockie := s[j]
        if child <= coockie {
            output++
            i++
            j++
        } else if child > coockie {
            j++
        }
    }

    return output
}