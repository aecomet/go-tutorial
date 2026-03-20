package part4

import (
	"fmt"
	"math"
)

type MethodsFuncsVertex struct {
	X, Y float64
}

func Abs(v MethodsFuncsVertex) float64 {
	return math.Sqrt(v.X*v.X + v.Y*v.Y)
}

func MethodsFuncsGo() {
	v := MethodsFuncsVertex{3, 4}
	fmt.Println(Abs(v))
}
