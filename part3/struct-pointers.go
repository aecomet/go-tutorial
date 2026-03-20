package part3

import "fmt"

type StructPointersVertex struct {
	X int
	Y int
}

func StructPointersGo() {
	v := StructPointersVertex{1, 2}
	p := &v
	p.X = 1e9
	fmt.Println(v)
}
