package part2

import (
	"fmt"
	"math"
)

func IfAndElsePow(x, n, lim float64) float64 {
	if v := math.Pow(x, n); v < lim {
		return v
	} else {
		fmt.Printf("%g >= %g\n", v, lim)
	}
	// can't use v here, though
	return lim
}

func IfAndElseGo() {
	fmt.Println(
		IfAndElsePow(3, 2, 10),
		IfAndElsePow(3, 3, 20),
	)
}
