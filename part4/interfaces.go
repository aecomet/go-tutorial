package part4

import (
	"fmt"
	"math"
)

type Abser interface {
	Abs() float64
}

func InterfacesGo() {
	var a Abser
	f := InterfacesMyFloat(-math.Sqrt2)
	v := InterfacesVertex{3, 4}

	a = f  // a InterfacesMyFloat implements Abser
	a = &v // a *InterfacesVertex implements Abser

	// In the following line, v is a InterfacesVertex (not *InterfacesVertex)
	// and does NOT implement Abser.
	// a = v

	fmt.Println(a.Abs())
}

type InterfacesMyFloat float64

func (f InterfacesMyFloat) Abs() float64 {
	if f < 0 {
		return float64(-f)
	}
	return float64(f)
}

type InterfacesVertex struct {
	X, Y float64
}

func (v *InterfacesVertex) Abs() float64 {
	return math.Sqrt(v.X*v.X + v.Y*v.Y)
}
