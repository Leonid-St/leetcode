// Last updated: 27.12.2026, 23:13:04
package main

func productExceptSelf(nums []int) []int {
    length := len(nums)
    answer := make([]int, length)
    
    // Шаг 1: Проход слева направо. 
    // Заполняем массив answer произведениями всех элементов слева.
    prefix := 1
    for i := 0; i < length; i++ {
        answer[i] = prefix
        prefix *= nums[i]
    }
    
    // Шаг 2: Проход справа налево.
    // Домножаем элементы в answer на произведения всех элементов справа.
    suffix := 1
    for i := length - 1; i >= 0; i-- {
        answer[i] *= suffix
        suffix *= nums[i]
    }
    
    return answer
}
