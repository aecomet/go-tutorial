package part4

import "fmt"

type IndirectionVertex struct {
	X, Y float64
}

func (v *IndirectionVertex) Scale(f float64) {
	v.X = v.X * f
	v.Y = v.Y * f
}

func ScaleFunc(v *IndirectionVertex, f float64) {
	v.X = v.X * f
	v.Y = v.Y * f
}

func IndirectionGo() {
	v := IndirectionVertex{3, 4}
	v.Scale(2)
	ScaleFunc(&v, 10)

	p := &IndirectionVertex{4, 3}
	p.Scale(3)
	ScaleFunc(p, 8)

	fmt.Println(v, p)
}
