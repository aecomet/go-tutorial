package part4

import (
	"image"
	"image/color"

	"golang.org/x/tour/pic"
)

type Image struct{}

func (Image) Bounds() image.Rectangle {
	return image.Rect(0, 0, 256, 256)
}

func (Image) ColorModel() color.Model {
	return color.RGBAModel
}

func (Image) At(x, y int) color.Color {
	v := uint8((x + y) / 2)
	return color.RGBA{R: v, G: v, B: 255, A: 255}
}

func ExerciseImagesGo() {
	m := Image{}
	pic.ShowImage(m)
}
