// Last updated: 27.12.2026, 23:09:55
type MyListNode struct {
    Val int
    Key int
    Next *MyListNode
}
const UPPER = 1000

type MyHashMap struct {
    array [UPPER]*MyListNode
}


func Constructor() MyHashMap {
    return MyHashMap{
        array: [UPPER]*MyListNode{},
    }
}

func(this *MyHashMap) getHash(key int) int {
    return key % len(this.array)
}

func (this *MyHashMap) Put(key int, value int)  {
    i := this.getHash(key)

    if this.array[i] == nil {
        this.array[i] = &MyListNode{
            Val:value,
            Key:key,
        }
        return

    }

    head := this.array[i]
    var prev *MyListNode 
    for head != nil {
        if head.Key == key {
            head.Val = value
            return
        }
        prev = head
        head = head.Next
    }
    prev.Next = &MyListNode{
        Key:key,
        Val:value,
    }
    
}


func (this *MyHashMap) Get(key int) int {

    i := this.getHash(key)
    if this.array[i] == nil {
        return  -1
    } 
    head := this.array[i]
    
    for head != nil {
        if head.Key == key{
            return head.Val
        }
        head = head.Next
    }

    return -1
}


func (this *MyHashMap) Remove(key int)  {
    i := this.getHash(key)
    head := this.array[i]
    var prev *MyListNode 
    for head != nil {
        if head.Key == key {
            if prev == nil {
                this.array[i] = head.Next
                return
            }
            prev.Next = head.Next

            return
        }
        prev = head
        head = head.Next
    }
}


/**
 * Your MyHashMap object will be instantiated and called as such:
 * obj := Constructor();
 * obj.Put(key,value);
 * param_2 := obj.Get(key);
 * obj.Remove(key);
 */