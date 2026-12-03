//go:build ignore

package example

import "sync"

// Before: WaitGroup.Add inside goroutine races with Wait
func RaceWorker() {
	var wg sync.WaitGroup
	go func() {
		wg.Add(1)
		defer wg.Done()
	}()
	wg.Wait()
}
