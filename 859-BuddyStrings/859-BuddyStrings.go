// Last updated: 27.12.2026, 23:09:37
func buddyStrings(s string, goal string) bool {
    // 1) у нас должно быть одинаковая длина
    lenS := len(s)
    lenGoal := len(goal)
    if lenS != lenGoal {
        return false
    }
    //2) если строки одинаковые то нужно проверить что есть
    // одинаковый символ который встречается ровно два раза 
    if goal == s {
            arrayFreq := make([]int, 26)
            for i := 0; i < lenS; i++ {
                //get one of 1-26
                arrayFreq[s[i] - 'a']++
                if arrayFreq[s[i] - 'a'] == 2 {
                    return true
                }
            }

            return false
    }
    //3) нужно найти ровно два индекса с разными символами 
    firstDiff := -1
    secondDiff := -1
    for i := 0; i < lenS; i++ {
        if s[i] != goal[i]{
            if firstDiff == -1 {
                firstDiff = i
            } else if secondDiff == -1 {
                secondDiff = i
            } else {
                return false
            }
        }
    }
    if firstDiff == -1 || secondDiff == -1 {
        return false
    }
    // когда нашли два  индекса с рахными символами то нужно понять
    // что это символ на первом индексе равен сиволу на втором индексе
    // и наоборот
    return s[secondDiff] == goal[firstDiff] && s[firstDiff] == goal[secondDiff]
}