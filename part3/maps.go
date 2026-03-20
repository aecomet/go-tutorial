package part3

import "fmt"

type MapsVertex struct {
	Lat, Long float64
}

var m map[string]MapsVertex

func MapsGo() {
	m = make(map[string]MapsVertex)
	m["Bell Labs"] = MapsVertex{
		40.68433, -74.39967,
	}
	fmt.Println(m["Bell Labs"])
}
