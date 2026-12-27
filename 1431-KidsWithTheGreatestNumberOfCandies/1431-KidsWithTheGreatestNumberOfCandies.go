// Last updated: 27.12.2026, 23:08:08
func kidsWithCandies(candies []int, extraCandies int) []bool {
    result := make([]bool,len(candies))

    maxCandies := candies[0]

    for _, c:= range candies  {
        if c > maxCandies {
            maxCandies = c
        }
    }

    for i, c := range candies  {
        if c + extraCandies >= maxCandies {
            result[i] = true
        } else {
            result[i] = false
        }
    }

    return result
}