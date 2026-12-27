// Last updated: 27.12.2026, 23:16:20
import (
    "slices"
    "cmp"
)

//Сортируем массив – это даст порядок и позволит избежать повторов.

// Фиксируем первый элемент тройки (пусть это будет nums[i]).

// Для оставшейся части справа от i запускаем поиск пары, которая в сумме с nums[i] даёт 0, то есть их сумма должна быть -nums[i].

// Пару ищем классическим методом двух указателей (left и right), двигая их навстречу друг другу.

// Если сумма трёх меньше 0 → надо увеличить → left++.

// Если больше 0 → надо уменьшить → right--.

// Если равна 0 → записали тройку, затем сдвигаем оба указателя, пропуская дубликаты.

// Таким образом, для каждого i мы выполняем O(n) операций, итого O(n²) – для 3000 это около 9 млн шагов, что отлично.
func threeSum(nums []int) [][]int {
    slices.SortFunc(nums, func(i , j int) int {
        return  cmp.Compare(i,j)
    })

    result := make([][]int,0)

//Input: nums = [-1,0,1,2,-1,-4]
// [-4,-1,-1,0,1,2,1]
//Output: [[-1,-1,2],[-1,0,1]]
    lenNums:= len(nums)
    for i := 0; i < lenNums - 2; i++ {
        left, right := i + 1, lenNums - 1

        if nums[i] > 0 {
            break
        }
        if i > 0 && nums[i] == nums[i-1] {
            continue
        }

        for left < right {
            sum := nums[i] + nums[left] + nums[right]  // nums[i] - nums[i]
            if sum < 0 {
                left++
            } else if sum > 0 {
                right--
            } else {
                result = append(result,[]int{nums[i],nums[left],nums[right]})
                left++
                right--

                for left < right && nums[left] == nums[left-1] {
                    left++
                } 

                for left < right && nums[right] == nums[right+1] {
                    right--
                } 
            }
        }

    }

    return result

}