package gobasic
const Size = 5
type Node struct{
	Key string 
	Value int 
	Next *Node 
	Occupied bool //hash set
}

func Hash(key string) int{
	var h uint
	for i:= 0; i< len(key); i++{
		h+= uint(key[i])
	}
	return int(h % Size) 
}

func Get(buckets *[Size]Node, key string) int {
	index := Hash(key)
	for current := &buckets[index]; current != nil; current = current.Next{
		if current.Key == key {
			return current.Value
		}
	}
	return 0
}

func Set(buckets *[Size]Node, key string, value int){
	p := &buckets[Hash(key)]
	if *p == (Node{}) {
		*p = Node{
			Key: key,
			Value: value,
			Occupied: true,
		}
		return
	}

	for p.Next != nil && p.Key != key {
		p = p.Next
	}

	if p.Key == key {
		p.Value = value
		p.Occupied = true
		return 
	}
	
	p.Next = &Node{
		Key: key, 
		Value: value,
		Occupied: true,
	}
}

// Main Hash table 
// func main(){
// 	var buckets [gobasic.Size]gobasic.Node

// 	buckets[gobasic.Hash("abc")] =gobasic.Node{
// 		Key: "abc", 
// 		Value: 22, 
// 		Next: nil, 
// 	}

// 	buckets[gobasic.Hash("bca")].Next = &gobasic.Node{
// 		Key: "bca",
// 		Value: 77,
// 		Next: nil,
// 	}
	
// 	fmt.Println(gobasic.Get(&buckets, "abc"))
// 	fmt.Println(gobasic.Get(&buckets, "bca"))
// 	fmt.Println(gobasic.Get(&buckets, "kk"))
// }



// Main Hash Set
// func main(){
// 	var buckets [gobasic.Size]gobasic.Node

// 	gobasic.Set(&buckets, "ab", 22)
// 	gobasic.Set(&buckets, "ba", 77)

// 	fmt.Println(gobasic.Get(&buckets, "ab"))
// 	fmt.Println(gobasic.Get(&buckets, "ba"))
// }