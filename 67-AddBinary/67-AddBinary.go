// Last updated: 27.12.2026, 23:15:03
func addBinary(a string, b string) string {

    // 0 + 0 > 0
    // 0 + 1 == 1 + 0 => 1 , 
    
    // 0 + 1  ( remember 1 ) == 1 + 0 ( remember 1 ) => 
    // => 0 , ( remember 1 ) 


    // 1 + 1 => 0 ( remember 1 )
    // 1 + 1 ( remember 1 )  =>  1 
    remember := 0

    pointA, pointB := len(a) - 1, len(b) - 1

    res := ""

    for pointA >= 0 || pointB >=0 || remember > 0  {

        sum := remember 

        if pointA >=0 {
            if a[pointA] == '1' {
                sum++
            }

            pointA--
        }

        if pointB >= 0 {
            if b[pointB] == '1' {
                sum++

            }

            pointB--
        }

        if sum == 0 {
            res = "0" + res
            remember = 0
        } else if sum == 1 {
            res = "1" + res
            remember = 0
        } else if sum == 2 {
            res = "0" + res
            remember = 1
        } else if sum == 3 {
            res = "1" + res
            remember = 1
        }
        // 0 -> 0 
        // 1 -> 0
        // 2 -> 1
        // 3 -> 1
        // if sum == 0 || sum == 1 {
        //     remember = 0 
        // } else if sum == 2 || sum == 3 {
        //     remember = 1 
        // }

        // remember = sum / 2
    }

    return res
}