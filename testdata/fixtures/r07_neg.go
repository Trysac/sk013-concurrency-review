package fixtures

import "sync"

func protectedMapWrite() {
	var mu sync.Mutex
	scores := make(map[string]int)
	go func() {
		mu.Lock()
		defer mu.Unlock()
		scores["alice"] = 1
	}()
}
