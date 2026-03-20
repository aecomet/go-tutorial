package part2

import (
	"fmt"
	"math"
)

func Sqrt(x float64) float64 {
	// Newton法を使ってxの平方根を求める
	// z² がxに最も近くなるようにzを反復的に調整する
	z := x
	for i := 0; i < 10; i++ {
		// Newton法の更新式: z_new = z - (z² - x) / (2z)
		z = z - (z*z-x)/(2*z)
	}
	return z
}

func ExerciseLoopsAndFunctionsGo() {
	// 標準ライブラリの math.Sqrt との比較
	testValue := 2.0
	result := Sqrt(testValue)
	expected := math.Sqrt(testValue)

	fmt.Printf("Sqrt(%v) = %v\n", testValue, result)
	fmt.Printf("math.Sqrt(%v) = %v\n", testValue, expected)
	fmt.Printf("Difference: %v\n", math.Abs(result-expected))
}
