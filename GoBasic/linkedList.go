package gobasic

import "fmt"
type LinkedList struct {
	Val int
	NextNode *LinkedList
}

func PrintList(head *LinkedList){
	if head == nil {
		fmt.Println("Rong")
		return
	}

	for ; head!=nil; head = head.NextNode {
		fmt.Printf("%d ", head.Val)
	}
	fmt.Println()
}

func CreateList(val int) *LinkedList {
	return &LinkedList{
		Val: val, 
		NextNode: nil,
	}
}

func AppendList(head *LinkedList, val int) {
	if head == nil {
		return
	}

	for head.NextNode != nil {  // go to last node
		head = head.NextNode
	}
	head.NextNode = CreateList(val)
}

func MapList(head *LinkedList, f func(int) int) {  // Function values
	for ; head != nil; head = head.NextNode {
		head.Val = f((head.Val))
	}
}

func X2 (x int) int {
	return x * 2
}

func X10 (x int) int {
	return x * 10
}

func Apply(head *LinkedList, f func(int, int) int) int {
	result := head.Val
	for head := head.NextNode; head != nil; head = head.NextNode {
		result = f(result, head.Val)
	}
	return result
}

func Add (x,y int) int {
	return x+y
}

func Sub (x,y int) int {
	return x-y
}
