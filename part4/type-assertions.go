package part4

import "fmt"

func TypeAssertionsGo() {
	var i interface{} = "hello"

	s := i.(string)
	fmt.Println(s)

	s, ok := i.(string)
	fmt.Println(s, ok)

	f, ok := i.(float64)
	fmt.Println(f, ok)

	// 単一戻り値の型アサーションは失敗すると panic になるため、
	// ここでも ", ok" 形式で安全に判定する。
	f, ok = i.(float64)
	if !ok {
		fmt.Println("i is not float64; skip direct assertion to avoid panic")
		return
	}
	fmt.Println(f, ok)
}
