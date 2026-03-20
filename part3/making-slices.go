package part3

import "fmt"

func MakingSlicesGo() {
	a := make([]int, 5)
	MakingSlicesPrintSlice("a", a)

	b := make([]int, 0, 5)
	MakingSlicesPrintSlice("b", b)

	c := b[:2]
	MakingSlicesPrintSlice("c", c)

	d := c[2:5]
	MakingSlicesPrintSlice("d", d)
}

func MakingSlicesPrintSlice(s string, x []int) {
	fmt.Printf("%s len=%d cap=%d %v\n",
		s, len(x), cap(x), x)
}
