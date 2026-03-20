package part5

import (
	"fmt"

	"golang.org/x/tour/tree"
)

// Walk walks the tree t sending all values
// from the tree to the channel ch.
func Walk(t *tree.Tree, ch chan int) {
	var walkInOrder func(node *tree.Tree)
	walkInOrder = func(node *tree.Tree) {
		if node == nil {
			return
		}
		walkInOrder(node.Left)
		ch <- node.Value
		walkInOrder(node.Right)
	}

	walkInOrder(t)
}

// Same determines whether the trees
// t1 and t2 contain the same values.
func Same(t1, t2 *tree.Tree) bool {
	ch1 := make(chan int)
	ch2 := make(chan int)

	go func() {
		Walk(t1, ch1)
		close(ch1)
	}()
	go func() {
		Walk(t2, ch2)
		close(ch2)
	}()

	for {
		v1, ok1 := <-ch1
		v2, ok2 := <-ch2

		if ok1 != ok2 {
			return false
		}
		if !ok1 {
			return true
		}
		if v1 != v2 {
			return false
		}
	}
}

func ExerciseEquivalentBinaryTreesGo() {
	// Walk のテスト: tree.New(1) から 1..10 が順に送られることを確認する
	ch := make(chan int)
	go func() {
		Walk(tree.New(1), ch)
		close(ch)
	}()
	for v := range ch {
		fmt.Println(v)
	}

	// Same のテスト
	fmt.Println(Same(tree.New(1), tree.New(1)))
	fmt.Println(Same(tree.New(1), tree.New(2)))
}
