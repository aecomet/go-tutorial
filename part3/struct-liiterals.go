package part3

import "fmt"

type StructLiteralsVertex struct {
	X, Y int
}

var (
	v1 = StructLiteralsVertex{1, 2}  // has type StructLiteralsVertex
	v2 = StructLiteralsVertex{X: 1}  // Y:0 is implicit
	v3 = StructLiteralsVertex{}      // X:0 and Y:0
	p  = &StructLiteralsVertex{1, 2} // has type *StructLiteralsVertex
)

func StructLiteralsGo() {
	fmt.Println(v1, p, v2, v3)
}
