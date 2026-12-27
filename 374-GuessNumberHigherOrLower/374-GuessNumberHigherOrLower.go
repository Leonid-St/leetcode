// Last updated: 27.12.2026, 23:12:06
/** 
 * Forward declaration of guess API.
 * @param  num   your guess
 * @return 	     -1 if num is higher than the picked number
 *			      1 if num is lower than the picked number
 *               otherwise return 0
 * func guess(num int) int;
 */

func guessNumber(n int) int {
    left, right := 1 , n

    var mid, g int
    for left <= right {
        mid = left + (right - left) / 2
        g = guess(mid)
        if g == 0 {
            return mid
        } else if g == -1 {
            right = mid - 1 
        } else {
            left = mid + 1
        }
    }

    return mid
}