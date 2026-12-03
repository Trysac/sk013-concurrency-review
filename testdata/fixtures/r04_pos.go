package fixtures

import "sync"

func copyMutexByValue(mu sync.Mutex) {
	_ = mu
}
