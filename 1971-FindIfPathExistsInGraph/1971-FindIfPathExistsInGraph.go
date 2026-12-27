// Last updated: 27.12.2026, 23:06:54
func validPath(n int, edges [][]int, source int, destination int) bool {
    parent := make([]int,n)
    rank := make([]int,n)

    var find func(x int) int

    find = func(x int) int {
        if parent[x] != x {
            parent[x] = find(parent[x])
        } 
        return parent[x]
    }

    var union func(i,j int) bool
    union = func(i,j int) bool{
        rI := find(i)
        rJ := find(j)
        if rI == rJ {
            return false
        }

        if rank[rI] < rank[rJ] {
            rI, rJ = rJ, rI
        }

        parent[rJ] = rI
        
        return true

    }

    for i:= range parent {
        parent[i] = i
    }

    for _, edge := range edges {
        e1, e2 := edge[0], edge[1]
        union(e1,e2)
    }

    return find(source) == find(destination)
}