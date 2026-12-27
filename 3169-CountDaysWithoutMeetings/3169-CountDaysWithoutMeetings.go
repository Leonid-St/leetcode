// Last updated: 27.12.2026, 23:05:56

func countDays(days int, meetings [][]int) int {
    result:= make([][]int,0)
    // [5,7],[1,3],[9,10]
    // [1,3] [5,6], [9,10]
    // [1 3] [5 6] [ 9 10]   
    // 
    // startLeft[i-1] := 1
    // 
    // endLeft[i-1] := 3
    // startRight[i] := 5
    //startRight[i] := 6
    // startRight - endLeft = 1 
    //[[2,4],[1,3]] 
    // [1 3] [2 4]
    // [1 4]
    // 4 -> ? 
    // 5 - 4 =1 
    // [2 3] [5 6] [8 9] days=10 -> 1 , 4 ,7,  10 -> 4
    // startLeft = [i-1] := 2
    // endLeft = [i-1] := 3
    // startRight = [i] := 5
    //startRight = [i] := 6
    // sum:= 0
    // sum += startRight - endLeft -> 2
    // globalLeft =  2 
    // globalRight = 9 
    //countLeft:= globalLeft - 1 
    //countRight:= days - globalRight
    // return sum + countLeft  + countRight 

    sort.Slice(meetings, func(i,j int) bool {
        return meetings[i][0] < meetings[j][0]
    })

    fmt.Println("sorted:",meetings)
    result = append(result , meetings[0])
    pos:=0
    for i := 1; i < len(meetings); i++ {
        prevRight := result[pos][1]
        nowLeft:=  meetings[i][0]
        nowRight:=  meetings[i][1]
        if (prevRight >=nowLeft)   && (prevRight <= nowRight) {
            result[pos][1] = nowRight
        }else  if prevRight > nowRight{
            continue
        } else{
            result = append(result, []int{nowLeft , nowRight} )
            pos++ 
        }
    }

    sum:= 0
    for i:=1; i < len(result); i++ {

        endLeft := result[i - 1][1]
        startRight:= result[i][0]
        sum = sum + (startRight - endLeft ) - 1

    }

    fmt.Println("result:=",result)
    
    leftEdge := 0
    rightEdge := 0
    if len(result) > 0 {
        leftEdge = result[0][0]
        rightEdge = result[len(result)-1][1]
    }

    countLeft:= 0

    if leftEdge != 1 {
        countLeft = leftEdge - 1
    }

    countRight:= 0

    if countRight != days {

        countRight = days - rightEdge
    }


    fmt.Println("sum",sum)
    fmt.Println("countLeft",countLeft)
    fmt.Println("countRight",countRight)

    return sum + countLeft + countRight
}