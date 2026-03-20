package part4

import (
	"fmt"
	"math"
)

type InterfaceValuesI interface {
	M()
}

type InterfaceValuesT struct {
	S string
}

func (t *InterfaceValuesT) M() {
	fmt.Println(t.S)
}

type InterfaceValuesF float64

func (f InterfaceValuesF) M() {
	fmt.Println(f)
}

func InterfaceValuesGo() {
	var i InterfaceValuesI

	i = &InterfaceValuesT{"Hello"}
	describe(i)
	i.M()

	i = InterfaceValuesF(math.Pi)
	describe(i)
	i.M()
}

func describe(i InterfaceValuesI) {
	fmt.Printf("(%v, %T)\n", i, i)
}
