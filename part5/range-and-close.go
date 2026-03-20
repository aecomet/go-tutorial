package part5

import (
	"fmt"
)

func RangeAndCLoseFibonacci(n int, c chan int) {
	x, y := 0, 1
	for i := 0; i < n; i++ {
		c <- x
		x, y = y, x+y
	}
	close(c)
}

func RangeAndCloseGo() {
	c := make(chan int, 10)
	go RangeAndCLoseFibonacci(cap(c), c)
	for i := range c {
		fmt.Println(i)
	}
}
