// Last updated: 27.12.2026, 23:10:58
func canPlaceFlowers(flowerbed []int, n int) bool {
    if len(flowerbed) == 1 {
        if flowerbed[0] == 0 && n == 0 {
            return true
        } else if flowerbed[0] == 0 && n == 1 {
            return true
        } else if flowerbed[0] == 0 && n == 0 {
            return true
        } else if flowerbed[0] == 1 && n == 1 {
            return false
        }
    }
    
    for i,f := range flowerbed {
        if n == 0 {
            break
        }


        if f == 0 && i == 0 {
            if flowerbed[i + 1] == 0 {
                flowerbed[i] = 1
                n--
            }
        } else if f == 0 && i == len(flowerbed) - 1 {
            if flowerbed[i - 1] == 0 {
                flowerbed[i] = 1
                n--
            }
        } else if f == 0 && flowerbed[i - 1] ==0 && flowerbed[i + 1] == 0 {
                flowerbed[i] = 1
                n--
        } 
    }

    if n == 0 {
        return true
    } 
    
    return false
}