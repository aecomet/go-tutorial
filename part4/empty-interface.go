package part4

import "fmt"

func EmptyInterfaceGo() {
	var i interface{}
	EmptyInterfaceDescribe(i)

	i = 42
	EmptyInterfaceDescribe(i)

	i = "hello"
	EmptyInterfaceDescribe(i)
}

func EmptyInterfaceDescribe(i interface{}) {
	fmt.Printf("(%v, %T)\n", i, i)
}
