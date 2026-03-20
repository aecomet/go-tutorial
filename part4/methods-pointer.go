package part4

import (
	"fmt"
	"math"
)

type MethodsPointerVertex struct {
	X, Y float64
}

func (v MethodsPointerVertex) Abs() float64 {
	return math.Sqrt(v.X*v.X + v.Y*v.Y)
}

func (v *MethodsPointerVertex) Scale(f float64) {
	v.X = v.X * f
	v.Y = v.Y * f
}

func MethodsPointerGo() {
	v := MethodsPointerVertex{3, 4}
	v.Scale(10)
	fmt.Println(v.Abs())
}
