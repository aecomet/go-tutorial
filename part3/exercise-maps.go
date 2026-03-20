package part3

import (
	"strings"

	"golang.org/x/tour/wc"
)

func WordCount(s string) map[string]int {
	counts := make(map[string]int)
	for _, word := range strings.Fields(s) {
		counts[word]++
	}

	return counts
}

func ExerciseMapsGo() {
	wc.Test(WordCount)
}
