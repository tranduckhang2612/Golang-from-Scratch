package gobasic
const Size = 5
type Node struct{
	Key string 
	Value int 
	Next *Node 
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