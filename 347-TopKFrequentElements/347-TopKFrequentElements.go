// Last updated: 27.12.2026, 23:12:17
func topKFrequent(nums []int, k int) []int {
    if len(nums) == 1 {
        return nums
    }
    // maxHeap
    
    // push := func (v int) {

    // }

    // pop := func() int{

    // }

    // siftUp := func(index int) {

    // }

    result := []int{}

    counts := map[int]int{}

    for _, n  := range nums {
        counts[n]++
    }

    type Elem struct {
        num int
        count int
    }

    countsArray := []Elem{}

    for n, count :=  range counts {
        countsArray = append(countsArray,Elem{num: n, count: count} )
    }

    less := func(a,b Elem) bool {
        return a.count < b.count
    }   

    swap := func(a,b int) {
       countsArray[a], countsArray[b] = countsArray[b], countsArray[a]
    }


    siftDown := func(n, parent int) {
        for {

            leftChild := 2 * parent + 1

            if leftChild >= n || leftChild < 0 {
                return
            }

            max := parent

            if less( countsArray[parent], countsArray[leftChild]) {
                max = leftChild
            }

            if rightChild := leftChild + 1; rightChild < n  &&
                less(countsArray[max], countsArray[rightChild])  {
                    max = rightChild
            }
            
            if max == parent {
                break
            }

            swap(max,parent)

            parent = max
        }
    }


    //heapify: 

    n := len(countsArray)
    for i := (n - 2) / 2; i >=0; i--  {
        siftDown(n, i)
    }

    
    pop := func() Elem {
        l := len(countsArray) - 1

        first := countsArray[0]

        swap(0, l)

        countsArray = countsArray[:l]

        siftDown(l, 0)

        return first 
    }

    for i := 0; i < k; i++ {
        m := pop()

        result = append(result, m.num) 


    }

    return result
}