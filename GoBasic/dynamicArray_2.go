package gobasic
// Hard version dynamic array
type Slice struct {
	Len int   // số người đang ngồi
	Cap int   // tổng số ghế
	Data []int // giúp chương trình tìm đến chiếc bàn đó trong bộ nhớ aka underlaying array
}

func SliceInit (initicalCap int) *Slice {   
	slice1 := Slice{
		Cap: initicalCap, 
		Data: make([]int, initicalCap), 
	}
	return &slice1
}

func AppendSlice (sl *Slice, newVal int){
	if sl.Len == sl.Cap {
		newCap := sl.Cap*2
		
		newData := make([]int, newCap)
		copy(newData, sl.Data[:sl.Len])
		sl.Data = newData
		sl.Cap = newCap
	}
	sl.Data[sl.Len] = newVal
	sl.Len++ 
}
// dynamicArraylv2.go  func main()
	// sl1 := gobasic.SliceInit(4)
	// for _, val := range [...]int{11,22,33,44,55} {
	// 	gobasic.AppendSlice(sl1, val)
	// 	fmt.Printf("%v len=%d cap=%d\n", sl1.Data[:sl1.Len], sl1.Len, sl1.Cap)
	// }

