package fixtures

import "sync"

func passMutexByPointer(mu *sync.Mutex) {
	mu.Lock()
	defer mu.Unlock()
}
