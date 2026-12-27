// Last updated: 27.12.2026, 23:13:38
func compareVersion(version1 string, version2 string) int {
    arrayfying := func(s string) []int {
        answer := []int{}
        num := []rune{}
        
        for _, r := range s {
            if r != '.' {
                num = append(num,r)
            } else {
                parsed, _ := strconv.Atoi(string(num))
                answer = append(answer, parsed)
                num = []rune{}
            }
        }

        if len(num) != 0 {
            parsed, _ := strconv.Atoi(string(num))
            answer = append(answer, parsed)
        }

        return answer
    }
    arraied1 := arrayfying(version1)
    arraied2 := arrayfying(version2)
    minLen := len(arraied2)
    if len(arraied1) < len(arraied2) {
        minLen = len(arraied1)
    }
    fmt.Println("arraied1",arraied1)
    fmt.Println("arraied2",arraied2)
    for i := 0; i < minLen; i++ {
        if arraied1[i] < arraied2[i] {
            return -1
        }
        if arraied1[i] > arraied2[i] {
            return 1
        }
    }

    if len(arraied1) < len(arraied2) {
        for i := minLen; i < len(arraied2); i++ {
            if arraied2[i] != 0 {
                return -1
            } 
        }
    } else if len(arraied1) > len(arraied2) {
        for  i := minLen; i < len(arraied1); i++ {
            if arraied1[i] != 0 {
                return 1
            } 
        }
    }

    return 0


}