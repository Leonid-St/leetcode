// Last updated: 27.12.2026, 23:10:21
func accountsMerge(accounts [][]string) [][]string {

    V:=len(accounts)
    parent:= make([]int,V )
    rank:=make([]int,V )

    for i:= range parent{
        parent[i] = i
    }

    var find func(x int) int
    find = func(x int) int {

        if parent[x] != x {
            parent[x] = find(parent[x])
        }

        return  parent[x]
    } 

    union := func(x,y int) bool {
        rootX, rootY := find(x), find(y)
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

    ownership:= make(map[string]int) // email = account
    for i, a := range accounts {
        for j := 1 ; j < len(a); j++ {
            email := a[j]
            if _,ok:= ownership[email]; ok {
                union(i, ownership[email])
            }

            ownership[email] = i
        }
    }

    resultMap:= make(map[int][]string)

    result:= make([][]string,0)
    for email, owner := range ownership {
        oneAccount:= find(owner)
        resultMap[ oneAccount] =  append(resultMap[oneAccount],  email  )
    }

    for owner, emails :=range resultMap {
        ownerName:= accounts[owner][0] 

        mergedAccount := []string{ownerName} 
        slices.Sort(emails)
        mergedAccount = append(mergedAccount, emails...)
        result = append(result, mergedAccount)
    }
    
    return result
}