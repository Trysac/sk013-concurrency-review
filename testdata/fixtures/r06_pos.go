package fixtures

import "time"

func timerLeakInLoop(ch <-chan int, stop <-chan struct{}) {
	for {
		select {
		case <-ch:
		case <-time.After(time.Second):
		case <-stop:
			return
		}
	}
}
