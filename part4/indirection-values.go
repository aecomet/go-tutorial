package part4

import (
	"fmt"
	"math"
)

type IndirectionValuesVertex struct {
	X, Y float64
}

func (v IndirectionValuesVertex) Abs() float64 {
	return math.Sqrt(v.X*v.X + v.Y*v.Y)
}

func AbsFunc(v IndirectionValuesVertex) float64 {
	return math.Sqrt(v.X*v.X + v.Y*v.Y)
}

func IndirectionValuesGo() {
	v := IndirectionValuesVertex{3, 4}
	fmt.Println(v.Abs())
	fmt.Println(AbsFunc(v))

	p := &IndirectionValuesVertex{4, 3}
	fmt.Println(p.Abs())
	fmt.Println(AbsFunc(*p))
}
