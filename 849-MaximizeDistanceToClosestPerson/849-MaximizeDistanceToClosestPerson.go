// Last updated: 27.12.2026, 23:09:44
func maxDistToClosest(seats []int) int {


    last := -1
    ans := 0
    max := func(q,w int) int {
        if q > w {
            return q
        }
        return w
    }

    for i, s := range seats {
        if s == 1 {
            if last == -1 {
                ans = i
            } else {
                ans = max(ans, (i - last) / 2)
            }
            last = i
        }
    }
    return max(ans, len(seats) - 1 - last)

    // leftZero := 0
    // iMeetFirstOneLeft := 0
    // for i, s := range seats {
    //     if s == 1 {
    //         iMeetFirstOneLeft = i
    //         break
    //     }
    //     leftZero++
      
    // }
    // lenSeats := len(seats) 
    // rightZero := 0
    // iMeetFirstOneRight := lenSeats - 1 
    
    // for i := lenSeats - 1; i >= 0; i-- {
    //     if seats[i] == 1 {
    //         iMeetFirstOneRight = i
    //         break
    //     }
    //     rightZero++
    // }
    
    
    // if iMeetFirstOneRight == iMeetFirstOneLeft {
    //     if rightZero > leftZero{
    //         return rightZero   
    //     }
        
    //     return leftZero
       
    // }
    
    // zero := 0
    // max := 0
    // for i:=  iMeetFirstOneLeft; i <= iMeetFirstOneRight; i++ {
    //     if seats[i] == 0 {
    //         zero++
    //         continue
    //     }
        
    //     if zero % 2 == 0 {
    //         local := zero / 2
    //         if local > max {
    //             max = local    
    //         }
    //     } else {
    //         local := (zero / 2) + 1
    //         if local > max {
    //             max = local    
    //         }
    //     }
    //     zero = 0
        
    // }    
    // maxBorder := 0
    // if leftZero > rightZero{
    //   maxBorder = leftZero
    // } else {
    //     maxBorder = rightZero
    // }
    // if max > maxBorder {
    //     return max
    // }
    
    // return maxBorder
}