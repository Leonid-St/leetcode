// Last updated: 27.12.2026, 23:09:19
type RecentCounter struct {
    arr []int
}


func Constructor() RecentCounter {
    return RecentCounter {
        arr : []int{},
    }
}


func (this *RecentCounter) Ping(t int) int {

    this.arr = append(this.arr, t)
    for _, a := range this.arr {
        if a < t - 3000 {
            this.arr = this.arr[1:]
        }
    }


    return len(this.arr)
}


/**
 * Your RecentCounter object will be instantiated and called as such:
 * obj := Constructor();
 * param_1 := obj.Ping(t);
 */