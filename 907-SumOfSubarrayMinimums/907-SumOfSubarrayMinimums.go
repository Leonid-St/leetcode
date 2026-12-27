// Last updated: 27.12.2026, 23:09:20
func sumSubarrayMins(arr []int) int {

    //нам нужно найти минимумы во всех подмасивах неразрывных
    // можно перевернуть задачу как идем по всем числам
    // для каждого числа считаемм в скольких подмасивах неразрывных 
    // текщая чиселка минимальна.
    //

    // lenArr := len(arr)
    // // 2 1
    // sum :=0

    // for i:= 0; i <  lenArr; i++ {
    //     left := i
    //     right := i
 
    //     for left - 1 >= 0 && arr[left - 1] > arr[i] {
    //         left--
    //     }

    //     for right + 1 < lenArr &&  arr[right + 1] >= arr[i] {
    //         right++
    //     }
        
    //     // варианты слева
    //     leftCount :=  ( (i - left + 1 )) 
    //     // варианты справа
    //     rightCount := ( (right - i + 1) ) 
    //     sum  = (sum +  (leftCount * rightCount * arr[i]) ) % 1000000007  
    // }

    // return sum  

    //--
    // вторая оптимизация с монотонным стком - 
    // в стеке мы храним индексы элементов 
    // для каждого элемента arr[i] выполняем если стек не пуст 
    // то процессим стек 
    // берем mid := stack[len(stack)-1] элементы из стека  пока stack[len(stack)-1] >= arr[i]
    // каждый достатый элемент из стека являвется mid 
    // правая граница это i
    // левая граница это  stack[mid - 1] то есть предыдущий индекс к mid  
    // сумму считаем как rightCound := (i - mid) 
    // leftCount := -1
    // if len(stack) > 0 {
    //   leftCound = stack[len(stack)-1]
    //}
    // summa += leftCount * rightCount * arr[mid]


    // фиктивный нуль на случай если в стеке остануться чиселки
    arr = append(arr, 0)
    lenArr := len(arr)
    sum :=0
    stack := []int{}

    for i := 0; i < lenArr; i++ {
        for len(stack) > 0 && arr[stack[len(stack) -1]] >= arr[i] {
            mid := stack[len(stack)-1]
            stack = stack[:len(stack)-1]
            leftBound := -1
            if len(stack) > 0 {
                leftBound = stack[len(stack)-1]
            }
            rightCound:= i - mid

            leftCount := mid - leftBound
            
            sum = ( sum + (leftCount * rightCound * arr[mid]) )   % 10_000_000_07
        } 

        stack = append(stack, i)
    }


    return sum
}

    // subs := [][]int{}
    // lenArr := len(arr)
    // // 1 2 3 
    // // [1], [2], [3]
    // // [1,2], [2,3]
    // // [1,2,3]

    // for length := 1; length < lenArr +1; length++ {

    //     for i := 0; i < lenArr; i++ {
    //         localSubs := []int{}
    //         for j := i; j < i + length ; j++ {
    //             if j >= lenArr {
    //                 break
    //             }
    //             localSubs = append(localSubs, arr[j]) 
    //         }
    //         if len(localSubs) == length {
    //             subs = append(subs, localSubs)
    //         }

    //     }

    // }

    // lenSubs := len(subs)
    // sum := 0
    // for i := 0 ; i < lenSubs; i++ {
    //     sub := subs[i]
    //     lenSub := len(sub)
    //     min := sub[0]
    //     for j:= 0; j < lenSub; j++ {
    //         if sub[j] < min {
    //             min = sub[j]
    //         }
    //     } 

    //     sum += min
    // }
    // fmt.Println("subs",subs)
    
