// Last updated: 27.12.2026, 23:10:28
func findRedundantConnection(edges [][]int) []int {
    
    V:=0
    for _,e := range edges {
        if e[0] > V{ V= e[0]}
        if e[1] > V { V = e[1]}
    }

    V++
    
    parent:=make([]int, V)

    for i:=0;i < V; i++ {
        parent[i] = i
    }

    rank := make([]int,V)

    var find func(x int) int

    find = func(x int ) int {
        if parent[x] != x {
            parent[x] = find(parent[x])
        }

        return parent[x]
    }

    union := func(x,y int ) bool {
        rootX , rootY := find(x) , find(y)
        if rootX == rootY {
            return false
        }

        if rank[rootX]  < rank[rootY] {
            rootX , rootY = rootY, rootX
        }

        parent[rootY] = rootX

        if rank[rootX] == rank[rootY]{
            rank[rootX]++
        }

        return true
    }

    for _ ,e := range edges {
        if find(e[0] ) == find(e[1]  ) {
            return []int{e[0], e[1]}
        }

        union(e[0],e[1])
    }

    return []int{}
}