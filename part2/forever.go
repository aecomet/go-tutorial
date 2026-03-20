package part2

import (
	"time"
)

func ForeverGo() {
	// タイムアウトを入れないと無限ループして処理が終われないので、
	// time.After を使ってタイムアウトでループを抜けるようにしている
	timeout := time.After(1 * time.Second)

	for {
		select {
		case <-timeout:
			return
		default:
			// ループ処理（ここに実際の処理を追加）
			time.Sleep(100 * time.Millisecond)
		}
	}
}
