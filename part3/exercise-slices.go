package part3

import "golang.org/x/tour/pic"

func ExercisePic(dx, dy int) [][]uint8 {
	img := make([][]uint8, dy)
	for y := 0; y < dy; y++ {
		row := make([]uint8, dx)
		for x := 0; x < dx; x++ {
			row[x] = uint8((x + y) / 2)
		}
		img[y] = row
	}

	return img
}

func ExerciseSlicesGo() {
	pic.Show(ExercisePic)
}
