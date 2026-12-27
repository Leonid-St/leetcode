// Last updated: 27.12.2026, 23:16:30
func romanToInt(s string) int {
    m := map[rune]int{
        'M' : 1000,
        'D' : 500,
        'C' : 100,
        'L' : 50,
        'X' : 10,
        'V' : 5,
        'I' : 1,
    }
    sum := 0
    // var prev rune
    // for i, c := range s {
    //     if i > 0 {
    //         //4
    //         if prev  == 'I' && c == 'V'{
    //             sum += 4
    //             sum -= m[prev]
    //         // 9
    //         } else if prev == 'I' && c == 'X' {
    //             sum += 9
    //             sum -= m[prev]
    //         // 40
    //         } else if prev == 'X' && c == 'L' {
    //             sum += 40
    //             sum -= m[prev]
    //         // 90
    //         } else  if prev == 'X' && c == 'C' {
    //             sum += 90
    //             sum -= m[prev]
    //         // 400 
    //         } else if prev == 'C' && c == 'D' {
    //             sum += 400
    //             sum -= m[prev]
    //         // 900
    //         } else if prev == 'C' && c == 'M' {
    //             sum+= 900
    //             sum -= m[prev]
    //         } else {
    //             sum +=  m[c]
    //         }
    //     } else {
    //         sum +=  m[c]
    //     }

    //     prev = c

    // }


    for i, c := range s {
        if i + 1 < len(s) && m[rune(s[i])] < m[rune(s[i + 1])] {
            sum -= m[c]
        } else {
            sum +=m[c]
        }
    }

    return sum
}