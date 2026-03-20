package part4

import "fmt"

type InterfaceValuesWithNilI interface {
	M()
}

type InterfaceValuesWithNilT struct {
	S string
}

func (t *InterfaceValuesWithNilT) M() {
	if t == nil {
		fmt.Println("<nil>")
		return
	}
	fmt.Println(t.S)
}

func InterfaceValuesWithNilGo() {
	var i InterfaceValuesWithNilI

	var t *InterfaceValuesWithNilT
	i = t
	InterfaceValuesWithNilInter(i)
	i.M()

	i = &InterfaceValuesWithNilT{"hello"}
	InterfaceValuesWithNilInter(i)
	i.M()
}

func InterfaceValuesWithNilInter(i InterfaceValuesWithNilI) {
	fmt.Printf("(%v, %T)\n", i, i)
}
