package part4

import (
	"fmt"
	"math"
)

type MethodsPointersExplainedVertex struct {
	X, Y float64
}

func MethodsPointersExplainedAbs(v MethodsPointersExplainedVertex) float64 {
	return math.Sqrt(v.X*v.X + v.Y*v.Y)
}

func MethodsPointersExplainedScale(v *MethodsPointersExplainedVertex, f float64) {
	v.X = v.X * f
	v.Y = v.Y * f
}

func MethodsPointersExplainedGo() {
	v := MethodsPointersExplainedVertex{3, 4}
	MethodsPointersExplainedScale(&v, 10)
	fmt.Println(MethodsPointersExplainedAbs(v))
}
