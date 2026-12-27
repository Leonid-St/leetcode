// Last updated: 27.12.2026, 23:08:24
func makeConnected(n int, connections [][]int) int {
    if len(connections) < n-1{
        return -1   
    } 

    parent:= make([]int,n)
    rank := make([]int,n)
    count:=n
    for i:= range n {
        parent[i] = i
    }

    var find func(x int) int

    find = func(x int) int {
    if parent[x] != x {
        parent[x] = find(parent[x])
    }

    return parent[x]
   }

   union := func(x, y int) bool {
    rootX, rootY := find(x), find(y)

    if rootX == rootY {
        return false
    }

    if rank[rootX] < rank[rootY]{
        rootX, rootY = rootY, rootX
    }
    
    if rank[rootX] ==  rank[rootY]{
        rank[rootX]++
    }

    parent[rootY] = rootX
    count--

    return true
   }

    for i:= range connections {
       union(connections[i][0],connections[i][1])
    }

    ans:=0
    // [[0,1],[0,2],[1,2]] 3 
    for i := 0; i < n; i++ {
        if find(i) == i {
            ans++
        }
    }

    return  ans-1
}