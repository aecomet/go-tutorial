package part3

import "fmt"

type MapsLiteralContinuedVertex struct {
	Lat, Long float64
}

var mapsLiteralContinued = map[string]MapsLiteralContinuedVertex{
	"Bell Labs": {40.68433, -74.39967},
	"Google":    {37.42202, -122.08408},
}

func MapsLiteralContinuedGo() {
	fmt.Println(mapsLiteralContinued)
}
