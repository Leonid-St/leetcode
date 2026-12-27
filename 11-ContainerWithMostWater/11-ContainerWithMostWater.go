// Last updated: 27.12.2026, 23:16:31
func maxArea(height []int) int {
    
    min := func(x,y int) int {
        if x < y {
            return x
        }

        return y
    }

    pLeft , pRight := 0, len(height) - 1

    hLeft , hRight := height[pLeft], height[pRight]

    minH := min(hLeft, hRight)

    water := minH * ( pRight - pLeft)

    if len(height) == 2 {
        return water
    }

    var localWater int

    for pLeft < pRight {
        hLeft , hRight = height[pLeft], height[pRight]

        if hLeft < hRight {
            localWater = hLeft * ( pRight - pLeft)
            pLeft++
        } else {
            localWater = hRight * ( pRight - pLeft)
            pRight--
        }

        if localWater > water {
            water = localWater
        }
        
    }

	return water
}