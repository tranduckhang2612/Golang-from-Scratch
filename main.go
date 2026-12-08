package main

import (
	"fmt"
	"golang-from-scratch/GoBasic"
)

func main(){
	var buckets [gobasic.Size]gobasic.Node

	buckets[gobasic.Hash("abc")] =gobasic.Node{
		Key: "abc", 
		Value: 22, 
		Next: nil, 
	}

	buckets[gobasic.Hash("bca")].Next = &gobasic.Node{
		Key: "bca",
		Value: 77,
		Next: nil,
	}
	
	fmt.Println(gobasic.Get(&buckets, "abc"))
	fmt.Println(gobasic.Get(&buckets, "bca"))
	fmt.Println(gobasic.Get(&buckets, "kk"))

}

