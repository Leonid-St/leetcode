// Last updated: 27.12.2026, 23:05:28
func pathExistenceQueries(n int, nums []int, maxDiff int, queries [][]int) []bool {
    //disjoint set union
    // find , union, rank 

    // parent := make([]int, n) 

    // rank := make([]int, n)

    // for i := 0; i < n; i++ {
    //     parent[i] = i
    // }

    // var find func(x int) int 

    // find = func(x int) int {
    //     if parent[x] == x {
    //         return x
    //     }

    //     parent[x] = find(parent[x])

    //     return parent[x]
    // }

    // union := func(x, y int) {
    //     rootX := find(x)

    //     rootY := find(y)

    //     if parent[rootX]  == parent[rootY]{
    //         return
    //     }

    //     if rank[rootX] < rank[rootY] {
    //         parent[rootX] = rootY
    //     } else if rank[rootY] < rank[rootX] {
    //         parent[rootY] = rootX
    //     } else {
    //         parent[rootY] = rootX
    //         rank[rootY]++
    //     }
    // }

    // abc := func(a int) int {
    //     if a < 0 {
    //         return -a
    //     }

    //     return a
    // }

    // for i := range nums {
    //     for j := i; j < n; j++ {
    //         if abc(nums[i] - nums[j]) <= maxDiff{
    //             union(i, j)
    //         }
    //     }
    // }

    // answer := make([]bool, len(queries))

    // for  i, q:= range  queries{
    //     answer[i] = find(q[0]) == find(q[1])
    // }

    // return answer

    paths := make([]int, n)

    for i := 1; i < n ; i++ {
        if nums[i] - nums[i - 1] <= maxDiff {
            paths[i] = paths[i - 1]
        } else {
            paths[i] = paths[i - 1] + 1
        }

    }
    answer := make([]bool, len(queries))

    for i, q := range queries {
        if paths[ q[0] ]  == paths [ q[1] ]  {
            answer[i] = true
        }
    }

    return answer
}