package gobasic

func ReallocInt(OldArray []int, newCap int) []int {
	resize:= make([]int, newCap)
	copy(resize,OldArray)
	return resize
}