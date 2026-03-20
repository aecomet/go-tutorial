package part2

import "fmt"

func DeferGo() {
	defer fmt.Println("world")

	fmt.Println("hello")
}
