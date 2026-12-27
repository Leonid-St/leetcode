// Last updated: 27.12.2026, 23:06:43
func maxDistance(colors []int) int {
    maxDist:=0
    leftI, rightI:= 0, len(colors) - 1
    for {
        leftColor := colors[leftI]
        rightColor := colors[rightI]
        if leftColor == rightColor {
            leftI++
            continue
        }

        maxDist = rightI - leftI 

        break

    }


    leftI, rightI = 0, len(colors) - 1
    for {
        leftColor := colors[leftI]
        rightColor := colors[rightI]
        if leftColor == rightColor {
            rightI--
            continue
        }

        rightDist := rightI - leftI 
        if maxDist < rightDist{
            maxDist = rightDist
        }

        break

    }

    return maxDist
}