package fixtures

import "time"

func reusableTimerInLoop(ch <-chan int, stop <-chan struct{}) {
	timer := time.NewTimer(time.Second)
	defer timer.Stop()
	for {
		select {
		case <-ch:
		case <-timer.C:
			timer.Reset(time.Second)
		case <-stop:
			return
		}
	}
}
