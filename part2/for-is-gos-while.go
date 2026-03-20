package part2

import "fmt"

func ForLoopIsGosWhileGo() {
	sum := 1
	for sum < 1000 {
		sum += sum
	}
	fmt.Println(sum)
}
