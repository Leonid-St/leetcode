// Last updated: 27.12.2026, 23:11:09
func nextGreaterElement(nums1 []int, nums2 []int) []int {
    lenNums2 := len(nums2)
    // идея стека в том чтобы идти справа на лево и помещать на верх стека числа
    // которые еще не нашли свой самый большой впереди элемент
    // каждую итерацию мы берем новое число по индексу i и массива 
    // и смотрим в стек - если там на верху элемент который меньше то мы нашли пару
    // предыдущий = текущий
    // продолжаем вынимать из стека и смотреть 
    // предПредИдущий меньше ? 
    // если да то и для него нашли пару
    // предПредИдуший = текущий
    // --
    // кладем текущий на верх стека чтобы дальше искать для текущего пару

    stack := []int{}
    answerMap := map[int]int{} //записываем индексы индекс в nums1 = индекс в nums2
    for i := 0; i < lenNums2; i++ {
        //проводим сразу опирацию для предыдущих ждущих элементов сравнивая с текущим
        for len(stack) > 0 && nums2[i] > stack[len(stack) - 1] {
            answerMap[stack[len(stack) - 1]  ] = nums2[i]
            stack = stack[ : len(stack) - 1]
        }
        // кладет текущий ждать своего будущего большего элемента
        stack = append(stack, nums2[i])
    }
    for _, v := range stack {
        answerMap[v] = -1
    } 

    answer := []int{}

    for _, n := range nums1 {

        answer = append(answer, answerMap[n])
    }

    return answer

    // for i := 0; i < lenNums1; i++ {
    //     n := nums1[i]
    //     isFound := false
    //     appended := false
    //     for j := 0; j < lenNums2; j++ {
    //         if !isFound {
    //             if nums2[j] == n {
    //                 isFound = true
    //             }
    //             continue
    //         }
    //         if nums2[j] > n {
    //             answer = append(answer,nums2[j])
    //             appended = true
    //             break
    //         }
                
    //     }

    //     if !appended {
    //         answer = append(answer, -1)
    //     }

    // }

    return answer
}



