package main

import (
	// "fmt"
	"fmt"
	"golang-from-scratch/GoBasic"
)

func main(){
	var head *gobasic.LinkedList = gobasic.CreateList(10)

	gobasic.AppendList(head, 20)
	gobasic.AppendList(head, 30)
	gobasic.AppendList(head, 40)
	gobasic.AppendList(head, 50)

	gobasic.PrintList(head)

	gobasic.MapList(head, gobasic.X2)
	gobasic.PrintList(head)

	gobasic.MapList(head, gobasic.X10)
	gobasic.PrintList(head)

	applyList := gobasic.Apply(head, gobasic.Add)
	fmt.Println(applyList)

}

