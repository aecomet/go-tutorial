package part4

import "fmt"

type NilInterfaceValuesI interface {
	M()
}

func NilInterfaceValuesGo() {
	var i NilInterfaceValuesI
	NilInterfaceValuesDescribe(i)
	// i は nil のインターフェース値なので、そのままメソッドを呼ぶと panic になる。
	// サンプルを安全に実行できるように、nil のときは呼び出しをスキップする。
	if i == nil {
		fmt.Println("i is nil; skip i.M() to avoid panic")
		return
	}
	i.M()
}

func NilInterfaceValuesDescribe(i NilInterfaceValuesI) {
	fmt.Printf("(%v, %T)\n", i, i)
}
