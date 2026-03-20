package part3

import "fmt"

type StructFieldsVertex struct {
	X int
	Y int
}

func StructFieldsGo() {
	v := StructFieldsVertex{1, 2}
	v.X = 4
	fmt.Println(v.X)
}
