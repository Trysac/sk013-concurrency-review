//go:build ignore

package example

import "sync"

// After: WaitGroup.Add called in parent goroutine prior to launch
func SafeWorker() {
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
	}()
	wg.Wait()
}
