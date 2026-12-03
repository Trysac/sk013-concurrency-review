package fixtures

import "sync"

func missingDeferUnlock(mu *sync.Mutex) {
	mu.Lock()
	work()
}
