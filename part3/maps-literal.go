package part3

import "fmt"

type MapsLiteralVertex struct {
	Lat, Long float64
}

var mapsLiteral = map[string]MapsLiteralVertex{
	"Bell Labs": MapsLiteralVertex{
		40.68433, -74.39967,
	},
	"Google": MapsLiteralVertex{
		37.42202, -122.08408,
	},
}

func MapsLiteralGo() {
	fmt.Println(mapsLiteral)
}
