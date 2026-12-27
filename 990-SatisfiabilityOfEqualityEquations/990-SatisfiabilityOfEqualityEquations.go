// Last updated: 27.12.2026, 23:09:06
func equationsPossible(equations []string) bool {

    Set := make(map[rune]struct{})
    for _,e:=range equations {
        r:= []rune(e)
        Set[r[0]] = struct{}{}
        Set[r[1]] = struct{}{}
    }

    V:= len(Set)

    parent:= make(map[rune]rune,V)

    rank:= make(map[rune]int,V)

    var find func(x rune) rune 
    find = func(x rune)rune {
        if _, ok := parent[x]; !ok {
            parent[x] = x
            rank[x] = 1
        }

        if parent[x] != x {
            parent[x] = find(parent[x])
        }

        return parent[x]
    } 

    union := func(x, y rune) bool {
        rootX, rootY := find(x) , find(y)
        if rootX == rootY {
            return false
        }

        if rank[rootX] < rank[rootY] {
            rootX, rootY = rootY, rootX
        }

        parent[rootY] = rootX
        
        if rank[rootX] == rank[rootY] {
            rank[rootX]++
        }

        return true
    }

    for _, e := range equations{
        r := []rune(e)
        if r[1] == '=' {
            union(r[0] , r[3])
        }
    }

    for _, e := range equations {
        r := []rune(e)
        if r[1] == '!' && find(r[0]) == find(r[3]) {
            return false
        }
    }

    return true
}