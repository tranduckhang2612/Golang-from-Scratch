package main

import (
	"fmt" 
	"golang-from-scratch/GoBasic"
)

func main(){
	// dynamicArray.go
	capacity := 3
	arr := make([]int, capacity)
	arr[0] = 11
	arr[1] = 22
	arr[2] = 33

	fmt.Println(arr)
	// How to add 44 into arr with cap =3
	capacity++
	tmp := gobasic.ReallocInt(arr, capacity)
	arr = tmp
	arr[3] = 44
	
	fmt.Println(arr)

}

