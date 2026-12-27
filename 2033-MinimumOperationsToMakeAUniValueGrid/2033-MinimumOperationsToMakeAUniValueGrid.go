// Last updated: 27.12.2026, 23:06:53

func minOperations(grid [][]int, x int) int {

    line:= make([]int,len(grid)*len(grid[0]))
    pos:=0
    for i:= range grid {
        for j:=range grid[0] {
            line[pos] = grid[i][j]
            pos++
        }
    }

    // var sort func(slice[]int)
    // sort = func(slice[]int) {
    //     if len(slice) <2{
    //         return 
    //     }
    //     left, right:= 0, len(slice)-1
    //     pivot := len(slice) / 2

    //     slice[pivot], slice[right] = slice[right], slice[pivot]

    //     storeIndex := left

    //     for i := left; i < right; i++ {
    //         if slice[i] < slice[right] {
    //             slice[i] , slice[storeIndex] = slice[storeIndex] , slice[i]
    //             storeIndex++
    //         }
    //     }

    //     slice[pivot] , slice[right] = slice[right], slice[pivot]

    //     sort(slice[:storeIndex])
    //     sort(slice[storeIndex+1:])

    // }

    // sort(line)

    slices.Sort(line)

    result:=0
    mid:= line[(len(line) ) / 2  ]
    midDiv:= mid % x
    for _,l:= range line {
        if midDiv != (l % x) {
            return -1
        }

        //from mid to l by x 
        tmp := mid - l 
        if tmp < 0 {
            tmp = -tmp
        }

        result += tmp  / x
    }

    return result
}