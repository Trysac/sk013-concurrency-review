package fixtures

import "sync"

func properDeferUnlock(mu *sync.Mutex) {
	mu.Lock()
	defer mu.Unlock()
	work()
}
